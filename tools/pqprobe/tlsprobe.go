package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

// PQGroups are the post-quantum (hybrid or pure) TLS key exchange groups we test one by one.
var PQGroups = []tls.CurveID{
	tls.X25519MLKEM768,
	tls.SecP256r1MLKEM768,
	tls.SecP384r1MLKEM1024,
	tls.MLKEM1024,
}

func isPQGroup(id tls.CurveID) bool {
	for _, g := range PQGroups {
		if g == id {
			return true
		}
	}
	return false
}

// TLSResult describes one TLS endpoint.
type TLSResult struct {
	// Default is the handshake with a client that offers PQ and classical groups,
	// like current browsers do.
	Default *Handshake `json:"default,omitempty"`
	// Groups maps each PQ group to whether the server accepts it when offered alone.
	Groups []GroupSupport `json:"pq_groups"`
	Error  string         `json:"error,omitempty"`
}

type GroupSupport struct {
	Group     string `json:"group"`
	Supported bool   `json:"supported"`
	Error     string `json:"error,omitempty"`
}

type Handshake struct {
	Version           string   `json:"version"`
	Group             string   `json:"group"`
	GroupIsPQ         bool     `json:"group_is_pq"`
	HelloRetryRequest bool     `json:"hello_retry_request"`
	ALPN              string   `json:"alpn,omitempty"`
	Certificate       CertInfo `json:"certificate"`
	Chain             []string `json:"chain_signatures"`
	Verified          bool     `json:"verified"`
	VerifyError       string   `json:"verify_error,omitempty"`
}

type CertInfo struct {
	Subject            string `json:"subject"`
	Issuer             string `json:"issuer"`
	PublicKey          string `json:"public_key"`
	PublicKeyIsPQ      bool   `json:"public_key_is_pq"`
	SignatureAlgorithm string `json:"signature_algorithm"`
	NotAfter           string `json:"not_after"`
}

func describeKey(c *x509.Certificate) (string, bool) {
	switch k := c.PublicKey.(type) {
	case *rsa.PublicKey:
		return fmt.Sprintf("RSA-%d", k.N.BitLen()), false
	case *ecdsa.PublicKey:
		return "ECDSA " + k.Curve.Params().Name, false
	}
	name := c.PublicKeyAlgorithm.String()
	return name, isPQName(name)
}

func isPQName(s string) bool {
	s = strings.ToLower(s)
	for _, k := range []string{"ml-dsa", "mldsa", "slh-dsa", "slhdsa", "sphincs", "falcon", "fn-dsa"} {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

func certInfo(c *x509.Certificate) CertInfo {
	key, pq := describeKey(c)
	return CertInfo{
		Subject:            c.Subject.String(),
		Issuer:             c.Issuer.String(),
		PublicKey:          key,
		PublicKeyIsPQ:      pq,
		SignatureAlgorithm: c.SignatureAlgorithm.String(),
		NotAfter:           c.NotAfter.Format(time.DateOnly),
	}
}

func handshake(ctx context.Context, t Target, groups []tls.CurveID, roots *x509.CertPool) (*tls.ConnectionState, error) {
	cfg := &tls.Config{
		ServerName:       t.Host,
		CurvePreferences: groups,
		NextProtos:       []string{"h2", "http/1.1"},
		// We verify separately so that an unusual chain is reported, not fatal.
		InsecureSkipVerify: true,
		RootCAs:            roots,
	}
	if groups != nil {
		cfg.MinVersion = tls.VersionTLS13
	}
	raw, err := dialContext(ctx, t.Addr())
	if err != nil {
		return nil, err
	}
	defer raw.Close()
	if dl, ok := ctx.Deadline(); ok {
		_ = raw.SetDeadline(dl)
	}
	conn := tls.Client(raw, cfg)
	if err := conn.HandshakeContext(ctx); err != nil {
		return nil, err
	}
	st := conn.ConnectionState()
	return &st, nil
}

// isNetworkError separates "server refused the group" from "could not reach the server".
func isNetworkError(err error) bool {
	var ne net.Error
	var oe *net.OpError
	if errors.As(err, &oe) && oe.Op == "dial" {
		return true
	}
	if strings.HasPrefix(err.Error(), "dial proxy") || strings.HasPrefix(err.Error(), "proxy CONNECT") {
		return true
	}
	return errors.As(err, &ne) && ne.Timeout()
}

func ProbeTLS(ctx context.Context, t Target, timeout time.Duration, roots *x509.CertPool) *TLSResult {
	res := &TLSResult{}

	cctx, cancel := context.WithTimeout(ctx, timeout)
	st, err := handshake(cctx, t, nil, roots)
	cancel()
	if err != nil {
		res.Error = err.Error()
		return res
	}
	hs := &Handshake{
		Version:           tls.VersionName(st.Version),
		Group:             st.CurveID.String(),
		GroupIsPQ:         isPQGroup(st.CurveID),
		HelloRetryRequest: st.HelloRetryRequest,
		ALPN:              st.NegotiatedProtocol,
	}
	if len(st.PeerCertificates) > 0 {
		leaf := st.PeerCertificates[0]
		hs.Certificate = certInfo(leaf)
		for _, c := range st.PeerCertificates {
			hs.Chain = append(hs.Chain, c.SignatureAlgorithm.String())
		}
		inter := x509.NewCertPool()
		for _, c := range st.PeerCertificates[1:] {
			inter.AddCert(c)
		}
		_, verr := leaf.Verify(x509.VerifyOptions{DNSName: t.Host, Intermediates: inter, Roots: roots})
		hs.Verified = verr == nil
		if verr != nil {
			hs.VerifyError = verr.Error()
		}
	}
	res.Default = hs

	for _, g := range PQGroups {
		cctx, cancel := context.WithTimeout(ctx, timeout)
		_, err := handshake(cctx, t, []tls.CurveID{g}, roots)
		cancel()
		gs := GroupSupport{Group: g.String(), Supported: err == nil}
		if err != nil && isNetworkError(err) {
			gs.Error = err.Error()
		}
		res.Groups = append(res.Groups, gs)
	}
	return res
}
