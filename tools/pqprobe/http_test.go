package main

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProbeHTTPOIDC(t *testing.T) {
	mux := http.NewServeMux()
	srv := httptest.NewUnstartedServer(mux)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Alt-Svc", `h3=":443"; ma=86400`)
	})
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                "https://" + r.Host,
			"jwks_uri":                              "https://" + r.Host + "/jwks",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"keys":[{"kty":"RSA","alg":"RS256","use":"sig","kid":"a"}]}`))
	})
	srv.StartTLS()
	defer srv.Close()

	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())
	host, port, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "https://"))
	tgt := Target{Scheme: "tls", Host: host, Port: port, HTTP: true}

	h := ProbeHTTP(context.Background(), tgt, 5*time.Second, roots, true)
	if h.Error != "" {
		t.Fatal(h.Error)
	}
	if !h.HTTP3 {
		t.Error("Alt-Svc h3 not detected")
	}
	if h.OIDC == nil || len(h.OIDC.Keys) != 1 || h.OIDC.AnyPQ {
		t.Fatalf("oidc %+v", h.OIDC)
	}

	r := Report{Target: tgt, TLS: ProbeTLS(context.Background(), tgt, 5*time.Second, roots), HTTP: h}
	v := Judge(r)
	if !strings.Contains(v.Authentication.Detail, "OIDC tokens signed with RS256") {
		t.Errorf("authentication %+v", v.Authentication)
	}
}
