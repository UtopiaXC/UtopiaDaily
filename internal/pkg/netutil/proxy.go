package netutil

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	xproxy "golang.org/x/net/proxy"
)

// ProxyConfig defines outbound proxy settings scoped explicitly to a module context.
type ProxyConfig struct {
	Enabled bool
	URL     string
	NoProxy string
}

type proxyCtxKey struct{}

// WithProxyConfig attaches a module-specific outbound proxy configuration to ctx.
func WithProxyConfig(ctx context.Context, cfg ProxyConfig) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, proxyCtxKey{}, cfg)
}

// ProxyConfigFromContext extracts an explicit module-scoped proxy configuration from ctx.
func ProxyConfigFromContext(ctx context.Context) (ProxyConfig, bool) {
	if ctx == nil {
		return ProxyConfig{}, false
	}
	cfg, ok := ctx.Value(proxyCtxKey{}).(ProxyConfig)
	return cfg, ok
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

// NewHTTPClientWithProxy builds an *http.Client using the explicit proxy configuration.
func NewHTTPClientWithProxy(cfg ProxyConfig, timeout time.Duration) *http.Client {
	tr, err := BuildHTTPTransport(cfg)
	if err != nil {
		tr = http.DefaultTransport.(*http.Transport).Clone()
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: tr,
	}
}

// NewHTTPClientWithContext builds an *http.Client respecting any proxy attached to ctx.
func NewHTTPClientWithContext(ctx context.Context, timeout time.Duration) *http.Client {
	if cfg, ok := ProxyConfigFromContext(ctx); ok && cfg.Enabled {
		return NewHTTPClientWithProxy(cfg, timeout)
	}
	return NewHTTPClient(timeout)
}

// NewHTTPClient builds a direct *http.Client with no implicit global proxy.
func NewHTTPClient(timeout time.Duration) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	return &http.Client{
		Timeout:   timeout,
		Transport: tr,
	}
}
