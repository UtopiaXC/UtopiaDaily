package netutil

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	xproxy "golang.org/x/net/proxy"
)

// ProxyConfig defines global outbound proxy settings for HTTP clients and plugin subprocesses.
type ProxyConfig struct {
	Enabled bool
	URL     string
	NoProxy string
}

var (
	providerMu sync.RWMutex
	providerFn func() ProxyConfig
)

// SetProxyProvider registers the global callback used to read live proxy settings.
func SetProxyProvider(fn func() ProxyConfig) {
	providerMu.Lock()
	defer providerMu.Unlock()
	providerFn = fn
}

// CurrentProxyConfig returns the active proxy configuration from the registered provider.
func CurrentProxyConfig() ProxyConfig {
	providerMu.RLock()
	fn := providerFn
	providerMu.RUnlock()
	if fn == nil {
		return ProxyConfig{}
	}
	return fn()
}

// ValidateProxyURL validates that a proxy URL uses a supported scheme (http, https, socks5, socks5h) and includes a host.
func ValidateProxyURL(raw string) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("proxy URL cannot be empty")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return nil, err
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "http", "https", "socks5", "socks5h":
	default:
		return nil, errors.New("unsupported proxy scheme; use http, https, socks5, or socks5h")
	}
	if strings.TrimSpace(u.Host) == "" {
		return nil, errors.New("proxy URL missing host")
	}
	return u, nil
}

// ShouldBypassProxy checks whether host[:port] matches any entry in a comma-separated no_proxy list.
func ShouldBypassProxy(hostport, noProxy string) bool {
	if strings.TrimSpace(noProxy) == "" {
		return false
	}
	host := strings.TrimSpace(hostport)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(strings.Trim(host, "[]"))
	if host == "" {
		return false
	}
	for _, entry := range strings.Split(noProxy, ",") {
		p := strings.ToLower(strings.TrimSpace(entry))
		if p == "" {
			continue
		}
		if p == "*" {
			return true
		}
		if hp, _, err := net.SplitHostPort(p); err == nil {
			p = hp
		}
		p = strings.Trim(p, "[]")
		if strings.HasPrefix(p, ".") {
			suffix := strings.TrimPrefix(p, ".")
			if host == suffix || strings.HasSuffix(host, "."+suffix) {
				return true
			}
			continue
		}
		if host == p || strings.HasSuffix(host, "."+p) {
			return true
		}
	}
	return false
}

// BuildHTTPTransport constructs an http.Transport configured according to cfg.
func BuildHTTPTransport(cfg ProxyConfig) (*http.Transport, error) {
	base := http.DefaultTransport.(*http.Transport).Clone()
	if !cfg.Enabled || strings.TrimSpace(cfg.URL) == "" {
		return base, nil
	}
	parsed, err := ValidateProxyURL(cfg.URL)
	if err != nil {
		return nil, err
	}

	scheme := strings.ToLower(parsed.Scheme)
	switch scheme {
	case "http", "https":
		base.Proxy = func(req *http.Request) (*url.URL, error) {
			if ShouldBypassProxy(req.URL.Host, cfg.NoProxy) {
				return nil, nil
			}
			return parsed, nil
		}
		return base, nil
	case "socks5", "socks5h":
		dialer, err := buildSOCKS5Dialer(parsed)
		if err != nil {
			return nil, err
		}
		direct := &net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}
		base.Proxy = nil
		base.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			if ShouldBypassProxy(addr, cfg.NoProxy) {
				return direct.DialContext(ctx, network, addr)
			}
			if ctxDialer, ok := dialer.(xproxy.ContextDialer); ok {
				return ctxDialer.DialContext(ctx, network, addr)
			}
			return dialer.Dial(network, addr)
		}
		return base, nil
	default:
		return nil, errors.New("unsupported proxy scheme")
	}
}

func buildSOCKS5Dialer(parsed *url.URL) (xproxy.Dialer, error) {
	// Normalize socks5h to socks5 for x/net/proxy (x/net/proxy always passes unresolved domain names over SOCKS5)
	norm := *parsed
	if strings.EqualFold(norm.Scheme, "socks5h") {
		norm.Scheme = "socks5"
	}
	// If no port specified, default to 1080
	if _, _, err := net.SplitHostPort(norm.Host); err != nil {
		norm.Host = net.JoinHostPort(strings.Trim(norm.Host, "[]"), strconv.Itoa(1080))
	}
	direct := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	return xproxy.FromURL(&norm, direct)
}

// NewHTTPClient builds an *http.Client using the current global proxy settings.
// If proxy settings are invalid, it falls back cleanly to an unproxied client so callers never crash.
func NewHTTPClient(timeout time.Duration) *http.Client {
	tr, err := BuildHTTPTransport(CurrentProxyConfig())
	if err != nil {
		tr = http.DefaultTransport.(*http.Transport).Clone()
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: tr,
	}
}
