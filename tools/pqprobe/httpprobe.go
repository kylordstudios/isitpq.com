package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// HTTPResult holds HTTP-level findings that matter for PQ: whether HTTP/3 (QUIC) is
// advertised, which this tool does not probe, and the public-key algorithms an
// OpenID Connect issuer at this origin uses to sign tokens.
type HTTPResult struct {
	AltSvc string      `json:"alt_svc,omitempty"`
	HTTP3  bool        `json:"http3_advertised"`
	OIDC   *OIDCResult `json:"oidc,omitempty"`
	Error  string      `json:"error,omitempty"`
}

type OIDCResult struct {
	Issuer            string   `json:"issuer"`
	SigningAlgorithms []string `json:"id_token_signing_alg_values_supported"`
	JWKSURI           string   `json:"jwks_uri"`
	Keys              []JWK    `json:"keys"`
	AnyPQ             bool     `json:"any_pq"`
	Error             string   `json:"error,omitempty"`
}

type JWK struct {
	Kid string `json:"kid,omitempty"`
	Kty string `json:"kty"`
	Alg string `json:"alg,omitempty"`
	Crv string `json:"crv,omitempty"`
	Use string `json:"use,omitempty"`
}

// JOSE algorithm and key type names for post-quantum signatures (ML-DSA in JOSE/COSE drafts, AKP key type).
func isPQJOSE(s string) bool {
	s = strings.ToUpper(s)
	return strings.HasPrefix(s, "ML-DSA") || strings.HasPrefix(s, "SLH-DSA") || s == "AKP"
}

func ProbeHTTP(ctx context.Context, t Target, timeout time.Duration, roots *x509.CertPool, oidc bool) *HTTPResult {
	res := &HTTPResult{}
	client := &http.Client{
		Timeout: timeout,
		// Do not follow redirects: we report on this origin only.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{
			Proxy:           http.ProxyFromEnvironment,
			TLSClientConfig: &tls.Config{ServerName: t.Host, RootCAs: roots},
		},
	}
	origin := "https://" + t.Addr()
	if t.Port == "443" {
		origin = "https://" + t.Host
	}

	req, _ := http.NewRequestWithContext(ctx, http.MethodHead, origin+"/", nil)
	if resp, err := client.Do(req); err != nil {
		res.Error = err.Error()
	} else {
		resp.Body.Close()
		res.AltSvc = resp.Header.Get("Alt-Svc")
		res.HTTP3 = strings.Contains(res.AltSvc, "h3")
	}

	if oidc {
		res.OIDC = probeOIDC(ctx, client, origin)
	}
	return res
}

func getJSON(ctx context.Context, c *http.Client, url string, v any) (bool, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	req.Header.Set("Accept", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(body, v); err != nil {
		return false, nil // not JSON: no OIDC issuer here
	}
	return true, nil
}

// probeOIDC returns nil when the origin is not an OpenID Connect issuer.
func probeOIDC(ctx context.Context, c *http.Client, origin string) *OIDCResult {
	var disc struct {
		Issuer  string   `json:"issuer"`
		JWKSURI string   `json:"jwks_uri"`
		Algs    []string `json:"id_token_signing_alg_values_supported"`
	}
	ok, err := getJSON(ctx, c, origin+"/.well-known/openid-configuration", &disc)
	if err != nil || !ok || disc.JWKSURI == "" {
		return nil
	}
	res := &OIDCResult{Issuer: disc.Issuer, SigningAlgorithms: disc.Algs, JWKSURI: disc.JWKSURI}
	var jwks struct {
		Keys []JWK `json:"keys"`
	}
	if ok, err := getJSON(ctx, c, disc.JWKSURI, &jwks); err != nil || !ok {
		res.Error = fmt.Sprintf("could not read JWKS from %s", disc.JWKSURI)
	}
	res.Keys = jwks.Keys
	for _, a := range disc.Algs {
		res.AnyPQ = res.AnyPQ || isPQJOSE(a)
	}
	for _, k := range jwks.Keys {
		res.AnyPQ = res.AnyPQ || isPQJOSE(k.Kty) || isPQJOSE(k.Alg)
	}
	return res
}
