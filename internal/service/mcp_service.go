package service

import (
	"context"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/mcp"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
)

type MCPTokenView struct {
	ID          uint       `json:"id"`
	UserID      uint       `json:"user_id"`
	Name        string     `json:"name"`
	TokenPrefix string     `json:"token_prefix"`
	RawToken    string     `json:"raw_token,omitempty"`
	IsEnabled   bool       `json:"is_enabled"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type MCPSettingsView struct {
	Enabled      bool `json:"mcp_enabled"`
	AllowContent bool `json:"mcp_allow_content"`
}

type MCPOverview struct {
	Endpoint string               `json:"endpoint"`
	BaseURL  string               `json:"base_url"`
	Protocol string               `json:"protocol_version"`
	Settings MCPSettingsView      `json:"settings"`
	Tools    []mcp.ToolDefinition `json:"tools"`
	Tokens   []MCPTokenView       `json:"tokens"`
}

type MCPService struct {
	mcpRepo *repository.MCPRepository
	cfgRepo *repository.ConfigRepository
	server  *mcp.Server

	rateMu  sync.Mutex
	rateHit map[string][]time.Time
}

func NewMCPService(
	mcpRepo *repository.MCPRepository,
	cfgRepo *repository.ConfigRepository,
	server *mcp.Server,
) *MCPService {
	return &MCPService{
		mcpRepo: mcpRepo,
		cfgRepo: cfgRepo,
		server:  server,
		rateHit: make(map[string][]time.Time),
	}
}

func (s *MCPService) GetSettings() mcp.RuntimeSettings {
	return s.server.GetSettings()
}

func (s *MCPService) HandleRequest(ctx context.Context, raw []byte) (*mcp.Response, bool) {
	return s.server.HandleRequest(ctx, raw)
}

func (s *MCPService) AuthenticateRequest(rawToken string) (*model.MCPToken, error) {
	st := s.server.GetSettings()
	if !st.Enabled {
		return nil, common.NewAPIError(http.StatusServiceUnavailable, common.ErrValidationFailed)
	}
	tok := strings.TrimSpace(rawToken)
	if tok == "" {
		return nil, common.NewAPIError(http.StatusUnauthorized, common.ErrAuthUnauthorized)
	}
	rec, err := s.mcpRepo.AuthenticateToken(tok)
	if err != nil {
		return nil, common.NewAPIError(http.StatusUnauthorized, common.ErrAuthUnauthorized)
	}
	return rec, nil
}

// CheckRateLimit enforces the caller's role-based requests-per-minute limit.
// Returning <= 0 disables rate limiting.
func (s *MCPService) CheckRateLimit(actorKey string) (allowed bool, limit int, retryAfterSec int) {
	return s.CheckRateLimitWithLimit(actorKey, 5)
}

func (s *MCPService) CheckRateLimitWithLimit(actorKey string, limit int) (allowed bool, effectiveLimit int, retryAfterSec int) {
	if limit <= 0 {
		return true, 0, 0
	}

	now := time.Now().UTC()
	cutoff := now.Add(-1 * time.Minute)

	s.rateMu.Lock()
	defer s.rateMu.Unlock()
	if s.rateHit == nil {
		s.rateHit = make(map[string][]time.Time)
	}

	existing := s.rateHit[actorKey]
	kept := existing[:0]
	for _, ts := range existing {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= limit {
		s.rateHit[actorKey] = kept
		wait := time.Until(kept[0].Add(1 * time.Minute)).Seconds()
		retry := int(math.Ceil(wait))
		if retry < 1 {
			retry = 1
		}
		return false, limit, retry
	}
	kept = append(kept, now)
	s.rateHit[actorKey] = kept
	return true, limit, 0
}

func (s *MCPService) GetOverview() (*MCPOverview, error) {
	return s.GetOverviewForUser(0, true)
}

func (s *MCPService) GetOverviewForUser(userID uint, isAdmin bool) (*MCPOverview, error) {
	st := s.server.GetSettings()
	baseURL := ""
	if s.cfgRepo != nil {
		if m, err := s.cfgRepo.GetMap(); err == nil {
			baseURL = strings.TrimRight(strings.TrimSpace(m["base_url"]), "/")
		}
	}
	var (
		tokens []model.MCPToken
		err    error
	)
	if isAdmin || userID == 0 {
		tokens, err = s.mcpRepo.ListTokens()
	} else {
		tokens, err = s.mcpRepo.ListTokensByUser(userID)
	}
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	tokenViews := make([]MCPTokenView, 0, len(tokens))
	for _, t := range tokens {
		tokenViews = append(tokenViews, MCPTokenView{
			ID:          t.ID,
			UserID:      t.UserID,
			Name:        t.Name,
			TokenPrefix: t.TokenPrefix,
			RawToken:    t.RawToken,
			IsEnabled:   t.IsEnabled,
			LastUsedAt:  t.LastUsedAt,
			CreatedAt:   t.CreatedAt,
		})
	}
	return &MCPOverview{
		Endpoint: "/mcp",
		BaseURL:  baseURL,
		Protocol: mcp.ProtocolVersion,
		Settings: MCPSettingsView{
			Enabled:      st.Enabled,
			AllowContent: st.AllowContent,
		},
		Tools:  s.server.ToolDefinitions(),
		Tokens: tokenViews,
	}, nil
}

type SaveMCPSettingsInput struct {
	Enabled      *bool `json:"mcp_enabled"`
	AllowContent *bool `json:"mcp_allow_content"`
}

func (s *MCPService) SaveSettings(in SaveMCPSettingsInput) (*MCPSettingsView, error) {
	updates := make(map[string]string)
	if in.Enabled != nil {
		updates["mcp_enabled"] = strconv.FormatBool(*in.Enabled)
	}
	if in.AllowContent != nil {
		updates["mcp_allow_content"] = strconv.FormatBool(*in.AllowContent)
	}
	if len(updates) > 0 && s.cfgRepo != nil {
		if err := s.cfgRepo.SetMany(updates); err != nil {
			return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
		}
	}
	st := s.server.GetSettings()
	return &MCPSettingsView{
		Enabled:      st.Enabled,
		AllowContent: st.AllowContent,
	}, nil
}

type CreateMCPTokenResult struct {
	Token     MCPTokenView `json:"token"`
	RawSecret string       `json:"raw_secret"`
}

func (s *MCPService) CreateToken(userID uint, name string) (*CreateMCPTokenResult, error) {
	clean := strings.TrimSpace(name)
	if clean == "" {
		clean = "MCP Client"
	}
	rec, raw, err := s.mcpRepo.CreateToken(userID, clean)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return &CreateMCPTokenResult{
		Token: MCPTokenView{
			ID:          rec.ID,
			UserID:      rec.UserID,
			Name:        rec.Name,
			TokenPrefix: rec.TokenPrefix,
			RawToken:    raw,
			IsEnabled:   rec.IsEnabled,
			LastUsedAt:  rec.LastUsedAt,
			CreatedAt:   rec.CreatedAt,
		},
		RawSecret: raw,
	}, nil
}

func (s *MCPService) ensureTokenOwnership(actorUserID uint, isAdmin bool, id uint) error {
	if isAdmin {
		return nil
	}
	tok, err := s.mcpRepo.GetByID(id)
	if err != nil {
		return common.NewAPIError(http.StatusNotFound, common.ErrRecordNotFound)
	}
	if tok.UserID != actorUserID {
		return common.NewAPIError(http.StatusForbidden, common.ErrAuthForbidden)
	}
	return nil
}

func (s *MCPService) RenameToken(actorUserID uint, isAdmin bool, id uint, name string) error {
	clean := strings.TrimSpace(name)
	if clean == "" {
		return common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	if err := s.ensureTokenOwnership(actorUserID, isAdmin, id); err != nil {
		return err
	}
	if err := s.mcpRepo.RenameToken(id, clean); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}

func (s *MCPService) ToggleToken(actorUserID uint, isAdmin bool, id uint, enabled bool) error {
	if err := s.ensureTokenOwnership(actorUserID, isAdmin, id); err != nil {
		return err
	}
	if err := s.mcpRepo.SetTokenEnabled(id, enabled); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}

func (s *MCPService) DeleteToken(actorUserID uint, isAdmin bool, id uint) error {
	if err := s.ensureTokenOwnership(actorUserID, isAdmin, id); err != nil {
		return err
	}
	if err := s.mcpRepo.DeleteToken(id); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}
