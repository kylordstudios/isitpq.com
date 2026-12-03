package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"net/url"
)

// proxyFor returns the host of the proxy used for addr, or "".
func proxyFor(addr string) string {
	p, err := http.ProxyFromEnvironment(&http.Request{URL: &url.URL{Scheme: "https", Host: addr}})
	if err != nil || p == nil {
		return ""
	}
	return p.Host
}

// dialContext connects to addr, through the HTTP proxy from HTTPS_PROXY/NO_PROXY if one
// is set. A CONNECT tunnel carries raw bytes, so TLS and SSH handshakes still run
// end to end with the target and the probe sees exactly what the server offers.
func dialContext(ctx context.Context, addr string) (net.Conn, error) {
	var d net.Dialer
	req := &http.Request{URL: &url.URL{Scheme: "https", Host: addr}}
	proxy, err := http.ProxyFromEnvironment(req)
	if err != nil || proxy == nil {
		return d.DialContext(ctx, "tcp", addr)
	}
	conn, err := d.DialContext(ctx, "tcp", proxy.Host)
	if err != nil {
		return nil, fmt.Errorf("dial proxy %s: %w", proxy.Host, err)
	}
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	connect := fmt.Sprintf("CONNECT %s HTTP/1.1\r\nHost: %s\r\n", addr, addr)
	if u := proxy.User; u != nil {
		pw, _ := u.Password()
		cred := base64.StdEncoding.EncodeToString([]byte(u.Username() + ":" + pw))
		connect += "Proxy-Authorization: Basic " + cred + "\r\n"
	}
	if _, err := conn.Write([]byte(connect + "\r\n")); err != nil {
		conn.Close()
		return nil, err
	}
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("proxy CONNECT %s: %w", addr, err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		conn.Close()
		return nil, fmt.Errorf("proxy CONNECT %s: %s", addr, resp.Status)
	}
	if br.Buffered() > 0 {
		conn.Close()
		return nil, fmt.Errorf("proxy CONNECT %s: unexpected data after response", addr)
	}
	return conn, nil
}
