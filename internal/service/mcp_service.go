package service

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/mcp"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
)

type MCPTokenView struct {
	ID          uint       `json:"id"`
	UserID      uint       `json:"user_id"`
	Name        string     `json:"name"`
	TokenPrefix string     `json:"token_prefix"`
	IsEnabled   bool       `json:"is_enabled"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type MCPSettingsView struct {
	Enabled      bool `json:"mcp_enabled"`
	RequireAuth  bool `json:"mcp_require_auth"`
	MaxResults   int  `json:"mcp_max_results"`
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
	}
}

func (s *MCPService) GetSettings() mcp.RuntimeSettings {
	return s.server.GetSettings()
}

func (s *MCPService) HandleRequest(ctx context.Context, raw []byte) (*mcp.Response, bool) {
	return s.server.HandleRequest(ctx, raw)
}

func (s *MCPService) AuthenticateRequest(rawToken string) error {
	st := s.server.GetSettings()
	if !st.Enabled {
		return common.NewAPIError(http.StatusServiceUnavailable, common.ErrValidationFailed)
	}
	if !st.RequireAuth {
		return nil
	}
	tok := strings.TrimSpace(rawToken)
	if tok == "" {
		return common.NewAPIError(http.StatusUnauthorized, common.ErrAuthUnauthorized)
	}
	if _, err := s.mcpRepo.AuthenticateToken(tok); err != nil {
		return common.NewAPIError(http.StatusUnauthorized, common.ErrAuthUnauthorized)
	}
	return nil
}

func (s *MCPService) GetOverview() (*MCPOverview, error) {
	st := s.server.GetSettings()
	baseURL := ""
	if s.cfgRepo != nil {
		if m, err := s.cfgRepo.GetMap(); err == nil {
			baseURL = strings.TrimRight(strings.TrimSpace(m["base_url"]), "/")
		}
	}
	tokens, err := s.mcpRepo.ListTokens()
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
			RequireAuth:  st.RequireAuth,
			MaxResults:   st.MaxResults,
			AllowContent: st.AllowContent,
		},
		Tools:  s.server.ToolDefinitions(),
		Tokens: tokenViews,
	}, nil
}

type SaveMCPSettingsInput struct {
	Enabled      *bool `json:"mcp_enabled"`
	RequireAuth  *bool `json:"mcp_require_auth"`
	MaxResults   *int  `json:"mcp_max_results"`
	AllowContent *bool `json:"mcp_allow_content"`
}

func (s *MCPService) SaveSettings(in SaveMCPSettingsInput) (*MCPSettingsView, error) {
	updates := make(map[string]string)
	if in.Enabled != nil {
		updates["mcp_enabled"] = strconv.FormatBool(*in.Enabled)
	}
	if in.RequireAuth != nil {
		updates["mcp_require_auth"] = strconv.FormatBool(*in.RequireAuth)
	}
	if in.MaxResults != nil {
		v := *in.MaxResults
		if v < 1 {
			v = 1
		}
		if v > 100 {
			v = 100
		}
		updates["mcp_max_results"] = strconv.Itoa(v)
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
		RequireAuth:  st.RequireAuth,
		MaxResults:   st.MaxResults,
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
			IsEnabled:   rec.IsEnabled,
			LastUsedAt:  rec.LastUsedAt,
			CreatedAt:   rec.CreatedAt,
		},
		RawSecret: raw,
	}, nil
}

func (s *MCPService) ToggleToken(id uint, enabled bool) error {
	if err := s.mcpRepo.SetTokenEnabled(id, enabled); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}

func (s *MCPService) DeleteToken(id uint) error {
	if err := s.mcpRepo.DeleteToken(id); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}
