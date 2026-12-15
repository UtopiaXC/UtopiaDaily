package netutil

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidateAndBuildTransport(t *testing.T) {
	if _, err := ValidateProxyURL(""); err == nil {
		t.Fatal("expected empty proxy URL error")
	}
	if _, err := ValidateProxyURL("ftp://127.0.0.1:21"); err == nil {
		t.Fatal("expected unsupported scheme error")
	}
	if _, err := ValidateProxyURL("socks5://127.0.0.1:1080"); err != nil {
		t.Fatalf("unexpected error for valid socks5 URL: %v", err)
	}
	if _, err := ValidateProxyURL("socks5h://127.0.0.1:1080"); err != nil {
		t.Fatalf("unexpected error for valid socks5h URL: %v", err)
	}

	if tr, err := BuildHTTPTransport(ProxyConfig{Enabled: true, URL: "http://127.0.0.1:7890", NoProxy: "localhost,127.0.0.1"}); err != nil || tr == nil {
		t.Fatalf("expected valid http transport, got err=%v", err)
	}
	if tr, err := BuildHTTPTransport(ProxyConfig{Enabled: true, URL: "socks5h://127.0.0.1:1080", NoProxy: "localhost"}); err != nil || tr == nil {
		t.Fatalf("expected valid socks5h transport, got err=%v", err)
	}
}

func TestShouldBypassProxy(t *testing.T) {
	noProxy := "localhost, 127.0.0.1, .internal.local, api.example.com"
	if !ShouldBypassProxy("localhost:8000", noProxy) {
		t.Fatal("expected localhost to bypass")
	}
	if !ShouldBypassProxy("127.0.0.1:11434", noProxy) {
		t.Fatal("expected 127.0.0.1 to bypass")
	}
	if !ShouldBypassProxy("svc.internal.local:443", noProxy) {
		t.Fatal("expected subdomain to match .internal.local")
	}
	if !ShouldBypassProxy("api.example.com:443", noProxy) {
		t.Fatal("expected exact domain match")
	}
	if ShouldBypassProxy("github.com:443", noProxy) {
		t.Fatal("did not expect github.com to bypass")
	}
}

func TestStartLocalHTTPProxyBridgeWithNoProxyDirectPassThrough(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "ok-direct")
	}))
	defer target.Close()

	_, port, err := net.SplitHostPort(target.Listener.Addr().String())
	if err != nil {
		t.Fatalf("split addr failed: %v", err)
	}

	// SOCKS5 upstream isn't contacted because 127.0.0.1 matches no_proxy
	proxyURL, cleanup, err := StartLocalHTTPProxyBridge(ProxyConfig{
		Enabled: true,
		URL:     "socks5://127.0.0.1:1",
		NoProxy: "127.0.0.1,localhost",
	})
	if err != nil {
		t.Fatalf("StartLocalHTTPProxyBridge failed: %v", err)
	}
	defer cleanup()

	tr, err := BuildHTTPTransport(ProxyConfig{Enabled: true, URL: proxyURL})
	if err != nil {
		t.Fatalf("BuildHTTPTransport failed: %v", err)
	}
	client := &http.Client{Transport: tr}
	resp, err := client.Get("http://127.0.0.1:" + port + "/ping")
	if err != nil {
		t.Fatalf("bridge GET failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "ok-direct" {
		t.Fatalf("expected ok-direct, got %q", string(body))
	}
}
