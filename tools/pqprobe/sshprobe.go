package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

// OpenSSH10ClientKex is the default client key exchange preference of OpenSSH 10.
// The negotiated method is the first entry here that the server also offers (RFC 4253, 7.1).
var OpenSSH10ClientKex = []string{
	"mlkem768x25519-sha256",
	"sntrup761x25519-sha512",
	"sntrup761x25519-sha512@openssh.com",
	"curve25519-sha256",
	"curve25519-sha256@libssh.org",
	"ecdh-sha2-nistp256",
	"ecdh-sha2-nistp384",
	"ecdh-sha2-nistp521",
	"diffie-hellman-group-exchange-sha256",
	"diffie-hellman-group16-sha512",
	"diffie-hellman-group18-sha512",
	"diffie-hellman-group14-sha256",
}

type SSHResult struct {
	Banner       string   `json:"banner,omitempty"`
	Kex          []string `json:"kex_algorithms,omitempty"`
	PQKex        []string `json:"pq_kex_algorithms,omitempty"`
	OpenSSH10Kex string   `json:"openssh10_negotiates,omitempty"`
	HostKeys     []string `json:"host_key_algorithms,omitempty"`
	PQHostKeys   []string `json:"pq_host_key_algorithms,omitempty"`
	Error        string   `json:"error,omitempty"`
}

func isPQKex(name string) bool {
	n := strings.ToLower(name)
	for _, k := range []string{"mlkem", "sntrup", "kyber", "frodokem", "mceliece", "ntruprime"} {
		if strings.Contains(n, k) {
			return true
		}
	}
	return false
}

// KexInit holds the name-lists of an SSH_MSG_KEXINIT (RFC 4253, 7.1).
type KexInit struct {
	Kex      []string
	HostKeys []string
}

const msgKexInit = 20

// ParseKexInit parses the payload of an SSH_MSG_KEXINIT message.
func ParseKexInit(p []byte) (*KexInit, error) {
	if len(p) < 17 || p[0] != msgKexInit {
		return nil, errors.New("not a KEXINIT message")
	}
	p = p[17:] // message type and 16-byte cookie
	lists := make([][]string, 0, 2)
	for i := 0; i < 2; i++ {
		if len(p) < 4 {
			return nil, errors.New("truncated KEXINIT")
		}
		n := binary.BigEndian.Uint32(p)
		if uint32(len(p)-4) < n {
			return nil, errors.New("truncated KEXINIT name-list")
		}
		var names []string
		if n > 0 {
			names = strings.Split(string(p[4:4+n]), ",")
		}
		lists = append(lists, names)
		p = p[4+n:]
	}
	return &KexInit{Kex: lists[0], HostKeys: lists[1]}, nil
}

// readPacket reads one unencrypted SSH binary packet and returns its payload (RFC 4253, 6).
func readPacket(r io.Reader) ([]byte, error) {
	var hdr [5]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint32(hdr[:4])
	pad := uint32(hdr[4])
	if length < pad+1 || length > 256*1024 {
		return nil, fmt.Errorf("bad packet length %d", length)
	}
	body := make([]byte, length-1)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, err
	}
	return body[:length-1-pad], nil
}

// ProbeSSH reads the server's KEXINIT, which lists every key exchange and host key
// algorithm the server accepts. It never authenticates.
func ProbeSSH(ctx context.Context, t Target, timeout time.Duration) *SSHResult {
	res := &SSHResult{}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := dialContext(cctx, t.Addr())
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))

	if _, err := io.WriteString(conn, "SSH-2.0-isitpq-pqprobe\r\n"); err != nil {
		res.Error = err.Error()
		return res
	}
	br := bufio.NewReader(conn)
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			res.Error = fmt.Sprintf("reading banner: %v", err)
			return res
		}
		if strings.HasPrefix(line, "SSH-") {
			res.Banner = strings.TrimRight(line, "\r\n")
			break
		}
	}
	payload, err := readPacket(br)
	if err != nil {
		res.Error = fmt.Sprintf("reading KEXINIT: %v", err)
		return res
	}
	ki, err := ParseKexInit(payload)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	res.Kex, res.HostKeys = ki.Kex, ki.HostKeys
	for _, k := range ki.Kex {
		if isPQKex(k) {
			res.PQKex = append(res.PQKex, k)
		}
	}
	for _, h := range ki.HostKeys {
		if isPQName(h) {
			res.PQHostKeys = append(res.PQHostKeys, h)
		}
	}
	for _, k := range OpenSSH10ClientKex {
		if slices.Contains(ki.Kex, k) {
			res.OpenSSH10Kex = k
			break
		}
	}
	return res
}
