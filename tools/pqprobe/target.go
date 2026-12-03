package main

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// Target is one endpoint to probe.
type Target struct {
	Input  string `json:"input"`
	Scheme string `json:"scheme"` // "tls" or "ssh"
	Host   string `json:"host"`
	Port   string `json:"port"`
	// HTTP is true when the target speaks HTTPS, so HTTP-level checks apply.
	HTTP bool `json:"http"`
}

func (t Target) Addr() string { return net.JoinHostPort(t.Host, t.Port) }

// ParseTarget accepts https://host[:port][/path], ssh://[user@]host[:port],
// git@host:owner/repo (scp-like git remotes), host:port and bare host names.
func ParseTarget(in string) (Target, error) {
	s := strings.TrimSpace(in)
	t := Target{Input: in}

	// scp-like git remote: git@github.com:owner/repo.git
	if !strings.Contains(s, "://") && strings.Contains(s, "@") {
		at := strings.Index(s, "@")
		hostPart, _, _ := strings.Cut(s[at+1:], ":")
		t.Scheme, t.Host, t.Port = "ssh", hostPart, "22"
		return t, validate(t)
	}
	if !strings.Contains(s, "://") {
		s = "tls://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return t, fmt.Errorf("cannot parse %q: %w", in, err)
	}
	t.Host, t.Port = u.Hostname(), u.Port()
	switch u.Scheme {
	case "https":
		t.Scheme, t.HTTP = "tls", true
		if t.Port == "" {
			t.Port = "443"
		}
	case "tls":
		t.Scheme = "tls"
		if t.Port == "" {
			t.Port = "443"
		}
		t.HTTP = t.Port == "443"
	case "ssh", "git+ssh":
		t.Scheme = "ssh"
		if t.Port == "" {
			t.Port = "22"
		}
	default:
		return t, fmt.Errorf("unsupported scheme %q in %q (use https://, ssh:// or host:port)", u.Scheme, in)
	}
	return t, validate(t)
}

func validate(t Target) error {
	if t.Host == "" {
		return fmt.Errorf("no host in %q", t.Input)
	}
	return nil
}
