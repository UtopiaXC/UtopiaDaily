package netutil

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// StartLocalHTTPProxyBridge starts a loopback HTTP/CONNECT proxy that forwards traffic
// through the configured SOCKS5 proxy while respecting cfg.NoProxy.
// This enables external Python/Node/TS scripts using standard HTTP_PROXY/HTTPS_PROXY
// environment variables to traverse SOCKS5 proxies without extra third-party libraries.
func StartLocalHTTPProxyBridge(cfg ProxyConfig) (string, func(), error) {
	parsed, err := ValidateProxyURL(cfg.URL)
	if err != nil {
		return "", nil, err
	}
	dialer, err := buildSOCKS5Dialer(parsed)
	if err != nil {
		return "", nil, err
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}

	transport, err := BuildHTTPTransport(cfg)
	if err != nil {
		_ = ln.Close()
		return "", nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup

	direct := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	dialTarget := func(targetAddr string) (net.Conn, error) {
		if ShouldBypassProxy(targetAddr, cfg.NoProxy) {
			return direct.DialContext(ctx, "tcp", targetAddr)
		}
		return dialer.Dial("tcp", targetAddr)
	}

	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.EqualFold(r.Method, http.MethodConnect) {
				target := r.Host
				if _, _, err := net.SplitHostPort(target); err != nil {
					target = net.JoinHostPort(target, "443")
				}
				upstream, err := dialTarget(target)
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadGateway)
					return
				}
				hijacker, ok := w.(http.Hijacker)
				if !ok {
					_ = upstream.Close()
					http.Error(w, "hijacking not supported", http.StatusInternalServerError)
					return
				}
				clientConn, bufRW, err := hijacker.Hijack()
				if err != nil {
					_ = upstream.Close()
					return
				}
				if _, err := clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n")); err != nil {
					_ = clientConn.Close()
					_ = upstream.Close()
					return
				}
				relayBiDirectional(clientConn, bufRW, upstream)
				return
			}

			outReq := r.Clone(ctx)
			outReq.RequestURI = ""
			if outReq.URL.Scheme == "" {
				outReq.URL.Scheme = "http"
			}
			if outReq.URL.Host == "" {
				outReq.URL.Host = r.Host
			}
			outReq.Header.Del("Proxy-Connection")

			resp, err := transport.RoundTrip(outReq)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			defer func() { _ = resp.Body.Close() }()

			for k, vals := range resp.Header {
				for _, v := range vals {
					w.Header().Add(k, v)
				}
			}
			w.WriteHeader(resp.StatusCode)
			_, _ = io.Copy(w, resp.Body)
		}),
		ReadHeaderTimeout: 30 * time.Second,
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = srv.Serve(ln)
	}()

	cleanup := func() {
		cancel()
		_ = srv.Close()
		_ = ln.Close()
		transport.CloseIdleConnections()
		wg.Wait()
	}

	return "http://" + ln.Addr().String(), cleanup, nil
}

func relayBiDirectional(clientConn net.Conn, clientBuf *bufio.ReadWriter, upstream net.Conn) {
	defer func() {
		_ = clientConn.Close()
		_ = upstream.Close()
	}()
	if clientBuf != nil && clientBuf.Reader.Buffered() > 0 {
		buffered := make([]byte, clientBuf.Reader.Buffered())
		if n, err := clientBuf.Read(buffered); err == nil && n > 0 {
			_, _ = upstream.Write(buffered[:n])
		}
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(upstream, clientConn)
		if tc, ok := upstream.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(clientConn, upstream)
		if tc, ok := clientConn.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()
	wg.Wait()
}
