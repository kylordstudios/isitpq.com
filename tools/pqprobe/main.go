// Command pqprobe tests endpoints for post-quantum cryptography.
//
//	pqprobe https://github.com ssh://git@github.com https://token.actions.githubusercontent.com
//
// For TLS it reports the key exchange group a modern client negotiates, which
// post-quantum groups the server accepts, and the certificate's key and signature
// algorithms. For HTTPS origins it also checks for HTTP/3 and for an OpenID Connect
// issuer, whose token-signing keys are public-key authentication. For SSH it reads
// the server's KEXINIT, which lists every key exchange and host key algorithm the
// server accepts, without authenticating.
package main

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

type Report struct {
	Target   Target      `json:"target"`
	TLS      *TLSResult  `json:"tls,omitempty"`
	HTTP     *HTTPResult `json:"http,omitempty"`
	SSH      *SSHResult  `json:"ssh,omitempty"`
	Verdicts Verdicts    `json:"verdicts"`
	Error    string      `json:"error,omitempty"`
}

// Verdicts use the registry's terms: confidentiality (key exchange, encryption) and
// authentication (certificates, keys, signatures).
type Verdicts struct {
	Confidentiality Verdict  `json:"confidentiality"`
	Authentication  Verdict  `json:"authentication"`
	Notes           []string `json:"notes,omitempty"`
}

type Verdict struct {
	Answer string `json:"answer"` // yes, not-preferred, no, unknown
	Detail string `json:"detail"`
}

func main() {
	jsonOut := flag.Bool("json", false, "print JSON instead of text")
	timeout := flag.Duration("timeout", 10*time.Second, "timeout per connection")
	noOIDC := flag.Bool("no-oidc", false, "skip the OpenID Connect discovery check on HTTPS origins")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: pqprobe [flags] target...\n\n"+
			"Targets: https://host[:port], host[:port] (TLS), ssh://[user@]host[:port], git@host:owner/repo\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}

	roots, _ := x509.SystemCertPool()
	ctx := context.Background()
	var reports []Report
	failed := false
	for _, arg := range flag.Args() {
		r := Probe(ctx, arg, *timeout, roots, !*noOIDC)
		failed = failed || r.Error != ""
		reports = append(reports, r)
		if !*jsonOut {
			PrintText(os.Stdout, r)
		}
	}
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(reports)
	}
	if failed {
		os.Exit(1)
	}
}

func Probe(ctx context.Context, arg string, timeout time.Duration, roots *x509.CertPool, oidc bool) Report {
	t, err := ParseTarget(arg)
	r := Report{Target: t}
	if err != nil {
		r.Error = err.Error()
		return r
	}
	switch t.Scheme {
	case "tls":
		r.TLS = ProbeTLS(ctx, t, timeout, roots)
		if r.TLS.Error != "" {
			r.Error = r.TLS.Error
		} else if t.HTTP {
			r.HTTP = ProbeHTTP(ctx, t, timeout, roots, oidc)
		}
	case "ssh":
		r.SSH = ProbeSSH(ctx, t, timeout)
		r.Error = r.SSH.Error
	}
	r.Verdicts = Judge(r)
	if p := proxyFor(t.Addr()); p != "" && t.Scheme == "tls" {
		r.Verdicts.Notes = append(r.Verdicts.Notes, fmt.Sprintf(
			"connected through proxy %s: if it intercepts TLS (check the certificate issuer), these results describe the proxy, not the server", p))
	}
	return r
}

func Judge(r Report) Verdicts {
	v := Verdicts{
		Confidentiality: Verdict{Answer: "unknown"},
		Authentication:  Verdict{Answer: "unknown"},
	}
	if r.Error != "" {
		return v
	}
	switch {
	case r.TLS != nil && r.TLS.Default != nil:
		d := r.TLS.Default
		var accepted []string
		for _, g := range r.TLS.Groups {
			if g.Supported {
				accepted = append(accepted, g.Group)
			}
		}
		switch {
		case d.GroupIsPQ:
			v.Confidentiality = Verdict{"yes", fmt.Sprintf("negotiates %s by default", d.Group)}
		case len(accepted) > 0:
			v.Confidentiality = Verdict{"not-preferred", fmt.Sprintf(
				"accepts %s, but picks %s when the client also offers it", strings.Join(accepted, ", "), d.Group)}
		default:
			v.Confidentiality = Verdict{"no", fmt.Sprintf("negotiates %s; accepts no PQ group", d.Group)}
		}
		if d.HelloRetryRequest {
			v.Notes = append(v.Notes, "the server sent a HelloRetryRequest: it does not accept the client's first key share")
		}

		c := d.Certificate
		if c.PublicKeyIsPQ {
			v.Authentication = Verdict{"yes", fmt.Sprintf("%s certificate", c.PublicKey)}
		} else {
			v.Authentication = Verdict{"no", fmt.Sprintf("%s certificate signed with %s", c.PublicKey, c.SignatureAlgorithm)}
		}
		if r.HTTP != nil {
			if r.HTTP.HTTP3 {
				v.Notes = append(v.Notes, "HTTP/3 (QUIC) is advertised and not probed; browsers may use it instead of TCP TLS")
			}
			if o := r.HTTP.OIDC; o != nil {
				var algs []string
				for _, k := range o.Keys {
					algs = append(algs, strings.Trim(k.Kty+" "+k.Alg, " "))
				}
				if !o.AnyPQ {
					v.Authentication.Detail += fmt.Sprintf("; OIDC tokens signed with %s",
						strings.Join(uniq(append(o.SigningAlgorithms, algs...)), ", "))
				} else {
					v.Notes = append(v.Notes, "the OIDC issuer advertises a post-quantum signing algorithm")
				}
			}
			v.Notes = append(v.Notes, "API authentication (tokens, signed requests, app keys) is not visible to a probe; check the service's documentation")
		}
	case r.SSH != nil:
		s := r.SSH
		switch {
		case s.OpenSSH10Kex != "" && isPQKex(s.OpenSSH10Kex):
			v.Confidentiality = Verdict{"yes", fmt.Sprintf("OpenSSH 10 negotiates %s; server offers %s",
				s.OpenSSH10Kex, strings.Join(s.PQKex, ", "))}
		case len(s.PQKex) > 0:
			v.Confidentiality = Verdict{"not-preferred", fmt.Sprintf("server offers %s", strings.Join(s.PQKex, ", "))}
		default:
			v.Confidentiality = Verdict{"no", "server offers no PQ key exchange"}
		}
		if len(s.PQHostKeys) > 0 {
			v.Authentication = Verdict{"yes", fmt.Sprintf("PQ host keys: %s", strings.Join(s.PQHostKeys, ", "))}
		} else {
			v.Authentication = Verdict{"no", fmt.Sprintf("host keys: %s", strings.Join(s.HostKeys, ", "))}
		}
		v.Notes = append(v.Notes, "accepted user key types are only visible after key exchange; check the service's documentation")
	}
	return v
}

func uniq(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		if x != "" && !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

var marks = map[string]string{"yes": "✔", "not-preferred": "◐", "no": "✘", "unknown": "?"}

func PrintText(w io.Writer, r Report) {
	fmt.Fprintf(w, "%s (%s %s)\n", r.Target.Input, r.Target.Scheme, r.Target.Addr())
	if r.Error != "" {
		fmt.Fprintf(w, "  error: %s\n\n", r.Error)
		return
	}
	v := r.Verdicts
	fmt.Fprintf(w, "  %s Confidentiality: %s: %s\n", marks[v.Confidentiality.Answer], v.Confidentiality.Answer, v.Confidentiality.Detail)
	fmt.Fprintf(w, "  %s Authentication:  %s: %s\n", marks[v.Authentication.Answer], v.Authentication.Answer, v.Authentication.Detail)
	if r.TLS != nil && r.TLS.Default != nil {
		d := r.TLS.Default
		fmt.Fprintf(w, "    %s, group %s, ALPN %q, certificate verified: %t\n", d.Version, d.Group, d.ALPN, d.Verified)
		fmt.Fprintf(w, "    certificate issuer: %s\n", d.Certificate.Issuer)
		for _, g := range r.TLS.Groups {
			state := map[bool]string{true: "accepted", false: "rejected"}[g.Supported]
			if g.Error != "" {
				state = "error: " + g.Error
			}
			fmt.Fprintf(w, "    %-20s %s\n", g.Group, state)
		}
	}
	if h := r.HTTP; h != nil {
		if h.Error != "" {
			fmt.Fprintf(w, "    HTTP check failed: %s\n", h.Error)
		}
		if o := h.OIDC; o != nil {
			var keys []string
			for _, k := range o.Keys {
				keys = append(keys, strings.TrimSpace(k.Kty+" "+k.Alg+" "+k.Crv))
			}
			fmt.Fprintf(w, "    OIDC issuer %s signs with %s; keys: %s\n", o.Issuer,
				strings.Join(o.SigningAlgorithms, ", "), strings.Join(uniq(keys), ", "))
			if o.Error != "" {
				fmt.Fprintf(w, "    OIDC: %s\n", o.Error)
			}
		}
	}
	if r.SSH != nil {
		fmt.Fprintf(w, "    banner %s\n    kex: %s\n", r.SSH.Banner, strings.Join(r.SSH.Kex, ", "))
	}
	for _, n := range v.Notes {
		fmt.Fprintf(w, "  note: %s\n", n)
	}
	fmt.Fprintln(w)
}
