package service

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/event"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/netutil"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"gorm.io/gorm"
)

type ProxyInput struct {
	Name        string `json:"name"`
	ProxyURL    string `json:"proxy_url"`
	NoProxy     string `json:"no_proxy"`
	Description string `json:"description"`
	Enabled     *bool  `json:"is_enable"`
}

type ProxyTestInput struct {
	ID       *uint  `json:"id,omitempty"`
	ProxyURL string `json:"proxy_url"`
	NoProxy  string `json:"no_proxy"`
	ProbeURL string `json:"probe_url,omitempty"`
}

type ProxyTestResult struct {
	OK         bool   `json:"ok"`
	LatencyMS  int64  `json:"latency_ms"`
	StatusCode int    `json:"status_code,omitempty"`
	Message    string `json:"message,omitempty"`
}

type ProxyOptionView struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Protocol string `json:"protocol"`
	ProxyURL string `json:"proxy_url"`
	Enabled  bool   `json:"is_enable"`
}

type ProxyService struct {
	proxyRepo *repository.ProxyRepository
	modRepo   *repository.ModuleRepository
	cfgRepo   *repository.ConfigRepository
	bus       *event.Bus
}

func NewProxyService(proxyRepo *repository.ProxyRepository, modRepo *repository.ModuleRepository, bus *event.Bus) *ProxyService {
	return &ProxyService{
		proxyRepo: proxyRepo,
		modRepo:   modRepo,
		bus:       bus,
	}
}

func (s *ProxyService) AttachConfigRepository(cfgRepo *repository.ConfigRepository) {
	s.cfgRepo = cfgRepo
}

func (s *ProxyService) List() ([]model.NetworkProxy, error) {
	list, err := s.proxyRepo.List()
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return list, nil
}

func (s *ProxyService) ListOptions() ([]ProxyOptionView, error) {
	list, err := s.proxyRepo.List()
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	out := make([]ProxyOptionView, 0, len(list))
	for _, p := range list {
		out = append(out, ProxyOptionView{
			ID:       p.ID,
			Name:     p.Name,
			Protocol: p.Protocol,
			ProxyURL: p.ProxyURL,
			Enabled:  p.Enabled,
		})
	}
	return out, nil
}

func (s *ProxyService) Create(in ProxyInput) (*model.NetworkProxy, error) {
	name := strings.TrimSpace(in.Name)
	proxyURL := strings.TrimSpace(in.ProxyURL)
	if name == "" || proxyURL == "" {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	parsed, err := netutil.ValidateProxyURL(proxyURL)
	if err != nil {
		return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{"detail": err.Error()})
	}
	if _, dupErr := s.proxyRepo.GetByName(name); dupErr == nil {
		return nil, common.NewAPIError(http.StatusConflict, common.ErrValidationFailed, map[string]any{"detail": "duplicate proxy name"})
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	noProxy := strings.TrimSpace(in.NoProxy)
	if noProxy == "" {
		noProxy = "localhost,127.0.0.1,::1"
	}
	rec := &model.NetworkProxy{
		Name:        name,
		Protocol:    strings.ToLower(parsed.Scheme),
		ProxyURL:    proxyURL,
		NoProxy:     noProxy,
		Description: strings.TrimSpace(in.Description),
		Enabled:     enabled,
	}
	if err := s.proxyRepo.Create(rec); err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if s.bus != nil {
		s.bus.Emit(model.EventLevelNormal, model.EventCategorySystem, "event.config.updated", map[string]any{
			"key": "network_proxy:" + rec.Name,
		}, nil, "config", "network_proxy")
	}
	return rec, nil
}

func (s *ProxyService) Update(id uint, in ProxyInput) (*model.NetworkProxy, error) {
	existing, err := s.proxyRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
		}
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	updates := make(map[string]any)
	if n := strings.TrimSpace(in.Name); n != "" {
		if n != existing.Name {
			if other, dupErr := s.proxyRepo.GetByName(n); dupErr == nil && other.ID != id {
				return nil, common.NewAPIError(http.StatusConflict, common.ErrValidationFailed, map[string]any{"detail": "duplicate proxy name"})
			}
		}
		updates["name"] = n
	}
	if u := strings.TrimSpace(in.ProxyURL); u != "" {
		parsed, err := netutil.ValidateProxyURL(u)
		if err != nil {
			return nil, common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed, map[string]any{"detail": err.Error()})
		}
		updates["proxy_url"] = u
		updates["protocol"] = strings.ToLower(parsed.Scheme)
	}
	updates["no_proxy"] = strings.TrimSpace(in.NoProxy)
	updates["description"] = strings.TrimSpace(in.Description)
	if in.Enabled != nil {
		updates["enabled"] = *in.Enabled
	}
	if err := s.proxyRepo.Update(id, updates); err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	updated, err := s.proxyRepo.GetByID(id)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if s.bus != nil {
		s.bus.Emit(model.EventLevelNormal, model.EventCategorySystem, "event.config.updated", map[string]any{
			"key": "network_proxy:" + updated.Name,
		}, nil, "config", "network_proxy")
	}
	return updated, nil
}

func (s *ProxyService) Delete(id uint) error {
	if _, err := s.proxyRepo.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
		}
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if err := s.proxyRepo.Delete(id); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if s.cfgRepo != nil {
		if rawGlobal, err := s.cfgRepo.Get("global_proxy_id"); err == nil && strings.TrimSpace(rawGlobal) == strconv.FormatUint(uint64(id), 10) {
			_ = s.cfgRepo.Set("global_proxy_id", "0")
		}
	}
	return nil
}

func (s *ProxyService) Test(ctx context.Context, in ProxyTestInput) (*ProxyTestResult, error) {
	proxyURL := strings.TrimSpace(in.ProxyURL)
	noProxy := strings.TrimSpace(in.NoProxy)
	if proxyURL == "" && in.ID != nil && *in.ID > 0 {
		rec, err := s.proxyRepo.GetByID(*in.ID)
		if err != nil {
			return nil, common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
		}
		proxyURL = rec.ProxyURL
		if noProxy == "" {
			noProxy = rec.NoProxy
		}
	}
	parsed, err := netutil.ValidateProxyURL(proxyURL)
	if err != nil {
		return &ProxyTestResult{OK: false, Message: err.Error()}, nil
	}
	cfg := netutil.ProxyConfig{
		Enabled: true,
		URL:     proxyURL,
		NoProxy: noProxy,
	}
	tr, err := netutil.BuildHTTPTransport(cfg)
	if err != nil {
		return &ProxyTestResult{OK: false, Message: err.Error()}, nil
	}

	start := time.Now()
	probeURL := strings.TrimSpace(in.ProbeURL)
	if probeURL != "" {
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodHead, probeURL, nil)
		if reqErr != nil {
			return &ProxyTestResult{OK: false, Message: reqErr.Error()}, nil
		}
		client := &http.Client{Timeout: 8 * time.Second, Transport: tr}
		resp, respErr := client.Do(req)
		if respErr != nil {
			return &ProxyTestResult{OK: false, LatencyMS: time.Since(start).Milliseconds(), Message: respErr.Error()}, nil
		}
		_ = resp.Body.Close()
		return &ProxyTestResult{
			OK:         true,
			LatencyMS:  time.Since(start).Milliseconds(),
			StatusCode: resp.StatusCode,
		}, nil
	}

	hostPort := resolveProxyHostPort(parsed)
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, dialErr := dialer.DialContext(ctx, "tcp", hostPort)
	if dialErr != nil {
		return &ProxyTestResult{OK: false, LatencyMS: time.Since(start).Milliseconds(), Message: dialErr.Error()}, nil
	}
	_ = conn.Close()
	return &ProxyTestResult{
		OK:        true,
		LatencyMS: time.Since(start).Milliseconds(),
	}, nil
}

func resolveProxyHostPort(parsed *url.URL) string {
	host := parsed.Host
	if _, _, err := net.SplitHostPort(host); err == nil {
		return host
	}
	defaultPort := 80
	switch strings.ToLower(parsed.Scheme) {
	case "https":
		defaultPort = 443
	case "http":
		defaultPort = 8080
	case "socks5", "socks5h":
		defaultPort = 1080
	}
	return net.JoinHostPort(strings.Trim(host, "[]"), strconv.Itoa(defaultPort))
}

// ResolveGlobalProxyConfig returns the active system-wide global proxy configuration, if enabled.
func (s *ProxyService) ResolveGlobalProxyConfig() (netutil.ProxyConfig, bool) {
	if s == nil || s.proxyRepo == nil || s.cfgRepo == nil {
		return netutil.ProxyConfig{}, false
	}
	rawID, err := s.cfgRepo.Get("global_proxy_id")
	if err != nil {
		return netutil.ProxyConfig{}, false
	}
	id64, err := strconv.ParseUint(strings.TrimSpace(rawID), 10, 64)
	if err != nil || id64 == 0 {
		return netutil.ProxyConfig{}, false
	}
	p, err := s.proxyRepo.GetByID(uint(id64))
	if err != nil || p == nil || !p.Enabled || strings.TrimSpace(p.ProxyURL) == "" {
		return netutil.ProxyConfig{}, false
	}
	return netutil.ProxyConfig{
		Enabled: true,
		URL:     p.ProxyURL,
		NoProxy: p.NoProxy,
	}, true
}

// ResolveContextForGlobal attaches the system-wide global proxy to ctx when configured and active.
func (s *ProxyService) ResolveContextForGlobal(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if existing, ok := netutil.ProxyConfigFromContext(ctx); ok && existing.Enabled {
		return ctx
	}
	cfg, ok := s.ResolveGlobalProxyConfig()
	if !ok {
		return ctx
	}
	return netutil.WithProxyConfig(ctx, cfg)
}

// ResolveContextForModule returns a context configured with the module's bound outbound proxy,
// falling back to the active system global proxy when the module has no dedicated proxy bound.
func (s *ProxyService) ResolveContextForModule(ctx context.Context, mod *model.Module) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if s != nil && s.proxyRepo != nil && mod != nil && mod.ProxyID != nil && *mod.ProxyID > 0 {
		p, err := s.proxyRepo.GetByID(*mod.ProxyID)
		if err == nil && p != nil && p.Enabled && strings.TrimSpace(p.ProxyURL) != "" {
			return netutil.WithProxyConfig(ctx, netutil.ProxyConfig{
				Enabled: true,
				URL:     p.ProxyURL,
				NoProxy: p.NoProxy,
			})
		}
	}
	return s.ResolveContextForGlobal(ctx)
}

// ResolveContextForModuleID loads module metadata and attaches any enabled module proxy (or global proxy) to ctx.
func (s *ProxyService) ResolveContextForModuleID(ctx context.Context, moduleID string) context.Context {
	if s == nil {
		return ctx
	}
	if s.modRepo != nil && moduleID != "" {
		if mod, err := s.modRepo.GetByID(moduleID); err == nil {
			return s.ResolveContextForModule(ctx, mod)
		}
	}
	return s.ResolveContextForGlobal(ctx)
}
