package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
)

const ProtocolVersion = "2025-03-26"

type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type ToolCallParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

type RuntimeSettings struct {
	Enabled      bool
	RequireAuth  bool
	MaxResults   int
	AllowContent bool
}

type Server struct {
	scraperRepo *repository.ScraperRepository
	clsRepo     *repository.ClassificationRepository
	modRepo     *repository.ModuleRepository
	cfgRepo     *repository.ConfigRepository
}

func NewServer(
	scraperRepo *repository.ScraperRepository,
	clsRepo *repository.ClassificationRepository,
	modRepo *repository.ModuleRepository,
	cfgRepo *repository.ConfigRepository,
) *Server {
	return &Server{
		scraperRepo: scraperRepo,
		clsRepo:     clsRepo,
		modRepo:     modRepo,
		cfgRepo:     cfgRepo,
	}
}

func (s *Server) GetSettings() RuntimeSettings {
	st := RuntimeSettings{
		Enabled:      true,
		RequireAuth:  true,
		MaxResults:   50,
		AllowContent: true,
	}
	if s.cfgRepo == nil {
		return st
	}
	m, err := s.cfgRepo.GetMap()
	if err != nil {
		return st
	}
	if v, ok := m["mcp_enabled"]; ok {
		st.Enabled = strings.EqualFold(strings.TrimSpace(v), "true")
	}
	if v, ok := m["mcp_require_auth"]; ok {
		st.RequireAuth = strings.EqualFold(strings.TrimSpace(v), "true")
	}
	if v, ok := m["mcp_max_results"]; ok {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 {
			st.MaxResults = n
		}
	}
	if st.MaxResults > 100 {
		st.MaxResults = 100
	}
	if v, ok := m["mcp_allow_content"]; ok {
		st.AllowContent = strings.EqualFold(strings.TrimSpace(v), "true")
	}
	return st
}

// HandleRequest processes a single MCP JSON-RPC 2.0 request.
// Returns (response, isNotification). When isNotification is true, no response body should be emitted.
func (s *Server) HandleRequest(ctx context.Context, raw []byte) (*Response, bool) {
	var req Request
	if err := json.Unmarshal(raw, &req); err != nil {
		return &Response{
			JSONRPC: "2.0",
			Error:   &RPCError{Code: -32700, Message: "parse error"},
		}, false
	}

	isNotification := len(req.ID) == 0 || string(req.ID) == "null"
	if strings.HasPrefix(req.Method, "notifications/") && isNotification {
		return nil, true
	}

	switch req.Method {
	case "initialize":
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": ProtocolVersion,
				"capabilities": map[string]any{
					"tools": map[string]any{
						"listChanged": false,
					},
				},
				"serverInfo": map[string]any{
					"name":    "utopia-daily-mcp",
					"version": "1.0.0",
				},
			},
		}, false

	case "ping":
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{},
		}, false

	case "tools/list":
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"tools": s.ToolDefinitions(),
			},
		}, false

	case "tools/call":
		var params ToolCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return &Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &RPCError{Code: -32602, Message: "invalid tools/call params"},
			}, false
		}
		res, isErr := s.callTool(ctx, params.Name, params.Arguments)
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]any{
					{
						"type": "text",
						"text": res,
					},
				},
				"isError": isErr,
			},
		}, false

	default:
		if isNotification {
			return nil, true
		}
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &RPCError{Code: -32601, Message: fmt.Sprintf("method not found: %s", req.Method)},
		}, false
	}
}

func (s *Server) ToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "search_news",
			Description: "Search stored news articles in UtopiaDaily by keywords, source module or display name, classification tag, and time window.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":  map[string]any{"type": "string", "description": "Keyword search across title, summary, content, and source"},
					"source": map[string]any{"type": "string", "description": "Scraper module ID or partial source name filter, such as bangumi_daily"},
					"tag":    map[string]any{"type": "string", "description": "Classification tag name filter"},
					"hours":  map[string]any{"type": "integer", "description": "Look back this many hours from now"},
					"days":   map[string]any{"type": "integer", "description": "Look back this many days from now if hours is omitted"},
					"limit":  map[string]any{"type": "integer", "description": "Maximum number of articles to return"},
				},
			},
		},
		{
			Name:        "get_latest_news",
			Description: "Fetch the most recently released news items, useful for checking today's updates from anime, tech, or general sources.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"hours":  map[string]any{"type": "integer", "description": "Lookback window in hours, defaults to 24"},
					"source": map[string]any{"type": "string", "description": "Optional source name or module ID filter"},
					"tag":    map[string]any{"type": "string", "description": "Optional tag name filter"},
					"limit":  map[string]any{"type": "integer", "description": "Maximum number of articles to return"},
				},
			},
		},
		{
			Name:        "get_article_detail",
			Description: "Retrieve full metadata, summary, content, source link, and assigned classification tags for a specific article ID.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id": map[string]any{"type": "integer", "description": "Numeric article ID"},
				},
				"required": []string{"id"},
			},
		},
		{
			Name:        "list_news_sources",
			Description: "List configured news scraper modules and active source names present in the database.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
		{
			Name:        "list_news_tags",
			Description: "List available classification tag profiles, groups, and tag names configured in the library.",
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
	}
}

type mcpWhitelistKey struct{}

type mcpWhitelistValue struct {
	isAdmin    bool
	allowedIDs []string
	allowedSet map[string]bool
}

// WithModuleWhitelist attaches the caller's role-based scraper module whitelist to ctx.
func WithModuleWhitelist(ctx context.Context, isAdmin bool, allowedIDs []string) context.Context {
	set := make(map[string]bool, len(allowedIDs))
	for _, id := range allowedIDs {
		if id != "" {
			set[id] = true
		}
	}
	return context.WithValue(ctx, mcpWhitelistKey{}, mcpWhitelistValue{
		isAdmin:    isAdmin,
		allowedIDs: allowedIDs,
		allowedSet: set,
	})
}

func moduleWhitelistFromContext(ctx context.Context) (bool, []string, map[string]bool) {
	if ctx == nil {
		return false, nil, nil
	}
	v, ok := ctx.Value(mcpWhitelistKey{}).(mcpWhitelistValue)
	if !ok || v.isAdmin {
		return false, nil, nil
	}
	return true, v.allowedIDs, v.allowedSet
}

func (s *Server) callTool(ctx context.Context, name string, args map[string]any) (string, bool) {
	settings := s.GetSettings()
	if args == nil {
		args = map[string]any{}
	}

	switch name {
	case "search_news":
		return s.toolSearchNews(ctx, args, settings, 0)
	case "get_latest_news":
		defaultHours := 24
		if h := argInt(args, "hours", 0); h > 0 {
			defaultHours = h
		}
		return s.toolSearchNews(ctx, args, settings, defaultHours)
	case "get_article_detail":
		return s.toolGetArticleDetail(ctx, args, settings)
	case "list_news_sources":
		return s.toolListSources(ctx)
	case "list_news_tags":
		return s.toolListTags()
	default:
		return fmt.Sprintf("unknown tool: %s", name), true
	}
}

func (s *Server) toolSearchNews(ctx context.Context, args map[string]any, settings RuntimeSettings, defaultHours int) (string, bool) {
	limit := argInt(args, "limit", 20)
	if limit <= 0 {
		limit = 20
	}
	if settings.MaxResults > 0 && limit > settings.MaxResults {
		limit = settings.MaxResults
	}

	var since *time.Time
	hours := argInt(args, "hours", 0)
	days := argInt(args, "days", 0)
	if hours <= 0 && days <= 0 && defaultHours > 0 {
		hours = defaultHours
	}
	if hours > 0 {
		t := time.Now().Add(-time.Duration(hours) * time.Hour)
		since = &t
	} else if days > 0 {
		t := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
		since = &t
	}

	enforce, allowedIDs, _ := moduleWhitelistFromContext(ctx)
	items, total, err := s.scraperRepo.MCPQueryNews(repository.MCPNewsQueryParams{
		Query:            argString(args, "query"),
		Source:           argString(args, "source"),
		Tag:              argString(args, "tag"),
		Since:            since,
		Limit:            limit,
		EnforceWhitelist: enforce,
		AllowedModuleIDs: allowedIDs,
	})
	if err != nil {
		return fmt.Sprintf("query error: %v", err), true
	}

	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		entry := map[string]any{
			"id":          it.ID,
			"module_id":   it.ModuleID,
			"source":      it.Source,
			"title":       it.Title,
			"summary":     it.Summary,
			"url":         it.FromURL,
			"author":      it.Author,
			"released_at": it.DatetimeReleased.Format(time.RFC3339),
			"tags":        extractTagNames(it.ResultTags),
		}
		if settings.AllowContent && it.Content != "" {
			snippet := it.Content
			if len([]rune(snippet)) > 400 {
				snippet = string([]rune(snippet)[:400]) + "..."
			}
			entry["content_excerpt"] = snippet
		}
		out = append(out, entry)
	}

	payload, _ := json.MarshalIndent(map[string]any{
		"total_matched": total,
		"returned":      len(out),
		"articles":      out,
	}, "", "  ")
	return string(payload), false
}

func (s *Server) toolGetArticleDetail(ctx context.Context, args map[string]any, settings RuntimeSettings) (string, bool) {
	id := argInt(args, "id", 0)
	if id <= 0 {
		return "missing or invalid article id", true
	}
	rec, err := s.scraperRepo.GetDetailByID(uint(id))
	if err != nil || rec == nil {
		return fmt.Sprintf("article %d not found", id), true
	}
	if enforce, _, allowedSet := moduleWhitelistFromContext(ctx); enforce && !allowedSet[rec.ModuleID] {
		return fmt.Sprintf("article %d not found", id), true
	}
	detail := map[string]any{
		"id":          rec.ID,
		"module_id":   rec.ModuleID,
		"source":      rec.Source,
		"title":       rec.Title,
		"summary":     rec.Summary,
		"url":         rec.FromURL,
		"author":      rec.Author,
		"released_at": rec.DatetimeReleased.Format(time.RFC3339),
		"tags":        extractTagNames(rec.ResultTags),
	}
	if rec.QuotationContent != "" {
		detail["quotation"] = map[string]any{
			"from":    rec.QuotationFrom,
			"url":     rec.QuotationURL,
			"at":      rec.QuotationAt,
			"content": rec.QuotationContent,
		}
	}
	if settings.AllowContent {
		detail["content"] = rec.Content
	}
	payload, _ := json.MarshalIndent(detail, "", "  ")
	return string(payload), false
}

func (s *Server) toolListSources(ctx context.Context) (string, bool) {
	enforce, _, allowedSet := moduleWhitelistFromContext(ctx)
	mods := make([]map[string]any, 0)
	if s.modRepo != nil {
		list, err := s.modRepo.ListByKind(model.ModuleKindScraper)
		if err == nil {
			for _, m := range list {
				if enforce && !allowedSet[m.ID] {
					continue
				}
				mods = append(mods, map[string]any{
					"module_id":   m.ID,
					"name":        m.NameKey,
					"description": m.DescriptionKey,
					"is_enabled":  m.Enabled,
				})
			}
		}
	}
	var sources []string
	if !enforce {
		sources, _ = s.scraperRepo.ListDistinctSources()
	} else {
		for _, m := range mods {
			if id, ok := m["module_id"].(string); ok && id != "" {
				sources = append(sources, id)
			}
		}
	}
	payload, _ := json.MarshalIndent(map[string]any{
		"modules":         mods,
		"article_sources": sources,
	}, "", "  ")
	return string(payload), false
}

func (s *Server) toolListTags() (string, bool) {
	if s.clsRepo == nil {
		return `{"profiles":[]}`, false
	}
	profiles, err := s.clsRepo.ListProfiles()
	if err != nil {
		return fmt.Sprintf("failed to list tags: %v", err), true
	}
	out := make([]map[string]any, 0, len(profiles))
	for _, p := range profiles {
		groups := make([]map[string]any, 0, len(p.Groups))
		for _, g := range p.Groups {
			tags := make([]map[string]any, 0, len(g.Tags))
			for _, t := range g.Tags {
				tags = append(tags, map[string]any{
					"id":   t.ID,
					"name": t.Name,
				})
			}
			groups = append(groups, map[string]any{
				"id":   g.ID,
				"name": g.Name,
				"tags": tags,
			})
		}
		out = append(out, map[string]any{
			"id":         p.ID,
			"name":       p.Name,
			"is_default": p.IsDefault,
			"groups":     groups,
		})
	}
	payload, _ := json.MarshalIndent(map[string]any{
		"profiles": out,
	}, "", "  ")
	return string(payload), false
}

func extractTagNames(tags []model.ScraperResultTag) []string {
	if len(tags) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(tags))
	for _, rt := range tags {
		if rt.Tag != nil && rt.Tag.Name != "" {
			out = append(out, rt.Tag.Name)
		}
	}
	return out
}

func argString(args map[string]any, key string) string {
	v, ok := args[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return fmt.Sprint(v)
	}
	return strings.TrimSpace(s)
}

func argInt(args map[string]any, key string, fallback int) int {
	v, ok := args[key]
	if !ok || v == nil {
		return fallback
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	case json.Number:
		if parsed, err := n.Int64(); err == nil {
			return int(parsed)
		}
	case string:
		if parsed, err := strconv.Atoi(strings.TrimSpace(n)); err == nil {
			return parsed
		}
	}
	return fallback
}
