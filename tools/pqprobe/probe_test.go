package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"io"
	"math/big"
	"net"
	"strings"
	"testing"
	"time"
)

func TestParseTarget(t *testing.T) {
	cases := []struct {
		in, scheme, host, port string
		http                   bool
	}{
		{"https://github.com", "tls", "github.com", "443", true},
		{"https://example.org:8443/path", "tls", "example.org", "8443", true},
		{"example.org", "tls", "example.org", "443", true},
		{"mail.example.org:993", "tls", "mail.example.org", "993", false},
		{"ssh://git@github.com", "ssh", "github.com", "22", false},
		{"ssh://example.org:2222", "ssh", "example.org", "2222", false},
		{"git@github.com:owner/repo.git", "ssh", "github.com", "22", false},
	}
	for _, c := range cases {
		got, err := ParseTarget(c.in)
		if err != nil {
			t.Fatalf("%s: %v", c.in, err)
		}
		if got.Scheme != c.scheme || got.Host != c.host || got.Port != c.port || got.HTTP != c.http {
			t.Errorf("%s: got %+v", c.in, got)
		}
	}
	if _, err := ParseTarget("ftp://example.org"); err == nil {
		t.Error("ftp:// should be rejected")
	}
}

func nameList(names ...string) []byte {
	s := strings.Join(names, ",")
	b := binary.BigEndian.AppendUint32(nil, uint32(len(s)))
	return append(b, s...)
}

func kexInitPayload(kex, hostKeys []string) []byte {
	p := append([]byte{msgKexInit}, make([]byte, 16)...)
	p = append(p, nameList(kex...)...)
	p = append(p, nameList(hostKeys...)...)
	for range 8 {
		p = append(p, nameList()...)
	}
	return append(p, 0, 0, 0, 0, 0)
}

func packet(payload []byte) []byte {
	pad := 8 - (len(payload)+5)%8
	if pad < 4 {
		pad += 8
	}
	b := binary.BigEndian.AppendUint32(nil, uint32(1+len(payload)+pad))
	b = append(b, byte(pad))
	b = append(b, payload...)
	return append(b, make([]byte, pad)...)
}

// fakeSSHServer sends a banner (after a pre-banner line, as RFC 4253 allows) and a KEXINIT.
func fakeSSHServer(t *testing.T, kex, hostKeys []string) Target {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		_, _ = io.WriteString(c, "welcome\r\nSSH-2.0-fake\r\n")
		_, _ = c.Write(packet(kexInitPayload(kex, hostKeys)))
		_, _ = io.Copy(io.Discard, c)
	}()
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	return Target{Scheme: "ssh", Host: host, Port: port}
}

func TestProbeSSH(t *testing.T) {
	tgt := fakeSSHServer(t,
		[]string{"curve25519-sha256", "sntrup761x25519-sha512", "mlkem768x25519-sha256"},
		[]string{"ssh-ed25519", "ssh-mldsa44-ed25519"})
	r := Report{Target: tgt, SSH: ProbeSSH(context.Background(), tgt, 5*time.Second)}
	if r.SSH.Error != "" {
		t.Fatal(r.SSH.Error)
	}
	if r.SSH.Banner != "SSH-2.0-fake" {
		t.Errorf("banner %q", r.SSH.Banner)
	}
	// The client's preference decides: OpenSSH 10 prefers ML-KEM.
	if r.SSH.OpenSSH10Kex != "mlkem768x25519-sha256" {
		t.Errorf("negotiated %q", r.SSH.OpenSSH10Kex)
	}
	v := Judge(r)
	if v.Confidentiality.Answer != "yes" || v.Authentication.Answer != "yes" {
		t.Errorf("verdicts %+v", v)
	}
}

func TestProbeSSHClassical(t *testing.T) {
	tgt := fakeSSHServer(t, []string{"curve25519-sha256"}, []string{"ssh-ed25519"})
	v := Judge(Report{Target: tgt, SSH: ProbeSSH(context.Background(), tgt, 5*time.Second)})
	if v.Confidentiality.Answer != "no" || v.Authentication.Answer != "no" {
		t.Errorf("verdicts %+v", v)
	}
}

func selfSigned(t *testing.T, key any, pub any) (tls.Certificate, *x509.CertPool) {
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "localhost"},
		DNSNames:              []string{"localhost"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: cert}, pool
}

func tlsServer(t *testing.T, cert tls.Certificate, groups []tls.CurveID) Target {
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates:     []tls.Certificate{cert},
		CurvePreferences: groups,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				_ = c.(*tls.Conn).Handshake()
			}()
		}
	}()
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	return Target{Scheme: "tls", Host: "localhost", Port: port}
}

func ecdsaCert(t *testing.T) (tls.Certificate, *x509.CertPool) {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	return selfSigned(t, k, &k.PublicKey)
}

func TestProbeTLSHybridDefault(t *testing.T) {
	cert, pool := ecdsaCert(t)
	tgt := tlsServer(t, cert, nil) // Go's server defaults include X25519MLKEM768
	r := Report{Target: tgt, TLS: ProbeTLS(context.Background(), tgt, 5*time.Second, pool)}
	if r.TLS.Error != "" {
		t.Fatal(r.TLS.Error)
	}
	v := Judge(r)
	if v.Confidentiality.Answer != "yes" || !strings.Contains(v.Confidentiality.Detail, "X25519MLKEM768") {
		t.Errorf("confidentiality %+v", v.Confidentiality)
	}
	if v.Authentication.Answer != "no" || !strings.Contains(v.Authentication.Detail, "ECDSA P-256") {
		t.Errorf("authentication %+v", v.Authentication)
	}
	if !r.TLS.Default.Verified {
		t.Errorf("verify: %s", r.TLS.Default.VerifyError)
	}
}

func TestProbeTLSClassicalOnly(t *testing.T) {
	cert, pool := ecdsaCert(t)
	tgt := tlsServer(t, cert, []tls.CurveID{tls.X25519})
	r := Report{Target: tgt, TLS: ProbeTLS(context.Background(), tgt, 5*time.Second, pool)}
	for _, g := range r.TLS.Groups {
		if g.Supported || g.Error != "" {
			t.Errorf("group %+v", g)
		}
	}
	if v := Judge(r); v.Confidentiality.Answer != "no" {
		t.Errorf("confidentiality %+v", v.Confidentiality)
	}
}

func TestJudgeTLSNotPreferred(t *testing.T) {
	// A server that accepts ML-KEM alone but picks X25519 when offered both.
	// Go's TLS server follows the client's order, so we construct the result.
	r := Report{Target: Target{Scheme: "tls"}, TLS: &TLSResult{
		Default: &Handshake{Group: "X25519", Certificate: CertInfo{PublicKey: "RSA-2048"}},
		Groups:  []GroupSupport{{Group: "X25519MLKEM768", Supported: true}},
	}}
	if v := Judge(r); v.Confidentiality.Answer != "not-preferred" {
		t.Errorf("confidentiality %+v", v.Confidentiality)
	}
}

func TestProbeTLSMLDSACertificate(t *testing.T) {
	k, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	cert, pool := selfSigned(t, k, k.Public())
	tgt := tlsServer(t, cert, nil)
	r := Report{Target: tgt, TLS: ProbeTLS(context.Background(), tgt, 5*time.Second, pool)}
	if r.TLS.Error != "" {
		t.Fatal(r.TLS.Error)
	}
	if v := Judge(r); v.Authentication.Answer != "yes" {
		t.Errorf("authentication %+v (key %s)", v.Authentication, r.TLS.Default.Certificate.PublicKey)
	}
}
