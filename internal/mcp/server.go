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

const ErrCodeQuotaExceeded = -32029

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
		res, isErr, rpcErr := s.callTool(ctx, params.Name, params.Arguments)
		if rpcErr != nil {
			return &Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   rpcErr,
			}, false
		}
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
					"query":  map[string]any{"type": "string", "description": "Keyword search across title, summary, content, source, Level-2 tags, and Level-3 sub-tags"},
					"source": map[string]any{"type": "string", "description": "Scraper module ID or partial source name filter, such as bangumi_daily"},
					"tag":    map[string]any{"type": "string", "description": "Classification Level-2 tag or Level-3 sub-tag keyword filter"},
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
					"tag":    map[string]any{"type": "string", "description": "Optional Level-2 tag or Level-3 sub-tag keyword filter"},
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
		{
			Name:        "get_daily_digest",
			Description: "Retrieve a structured daily news digest for a specific date (YYYY-MM-DD, defaults to today) across permitted sources.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"date":   map[string]any{"type": "string", "description": "Target date in YYYY-MM-DD format, defaults to today"},
					"source": map[string]any{"type": "string", "description": "Optional scraper module ID or partial source name filter"},
					"limit":  map[string]any{"type": "integer", "description": "Maximum number of articles to return"},
				},
			},
		},
		{
			Name:        "get_news_stats",
			Description: "Return article counts grouped by permitted source modules and top classification tags within a time window.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"hours": map[string]any{"type": "integer", "description": "Lookback window in hours, defaults to 24"},
				},
			},
		},
		{
			Name:        "get_articles_by_tag",
			Description: "Fetch articles matching a specific classification tag name from permitted source modules.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"tag":   map[string]any{"type": "string", "description": "Classification tag name to filter by"},
					"hours": map[string]any{"type": "integer", "description": "Optional lookback window in hours"},
					"days":  map[string]any{"type": "integer", "description": "Optional lookback window in days"},
					"limit": map[string]any{"type": "integer", "description": "Maximum number of articles to return"},
				},
				"required": []string{"tag"},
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

type mcpRoleQuotaKey struct{}

// WithRoleQuota attaches the caller role's maximum MCP result limit to ctx.
func WithRoleQuota(ctx context.Context, maxResults int) context.Context {
	if maxResults <= 0 {
		maxResults = 50
	}
	return context.WithValue(ctx, mcpRoleQuotaKey{}, maxResults)
}

func roleMaxResultsFromContext(ctx context.Context) int {
	if ctx != nil {
		if v, ok := ctx.Value(mcpRoleQuotaKey{}).(int); ok && v > 0 {
			return v
		}
	}
	return 50
}

func resolveBoundedLimit(ctx context.Context, args map[string]any, fallback int) (int, *RPCError) {
	maxResults := roleMaxResultsFromContext(ctx)
	if rawVal, exists := args["limit"]; exists && rawVal != nil {
		reqLimit := argInt(args, "limit", fallback)
		if reqLimit <= 0 {
			reqLimit = fallback
		}
		if reqLimit > maxResults {
			return 0, &RPCError{
				Code:    ErrCodeQuotaExceeded,
				Message: fmt.Sprintf("requested limit %d exceeds role maximum %d", reqLimit, maxResults),
			}
		}
		return reqLimit, nil
	}
	if fallback > maxResults {
		return maxResults, nil
	}
	return fallback, nil
}

func (s *Server) callTool(ctx context.Context, name string, args map[string]any) (string, bool, *RPCError) {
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
		res, isErr := s.toolGetArticleDetail(ctx, args, settings)
		return res, isErr, nil
	case "list_news_sources":
		res, isErr := s.toolListSources(ctx)
		return res, isErr, nil
	case "list_news_tags":
		res, isErr := s.toolListTags()
		return res, isErr, nil
	case "get_daily_digest":
		return s.toolGetDailyDigest(ctx, args, settings)
	case "get_news_stats":
		res, isErr := s.toolGetNewsStats(ctx, args)
		return res, isErr, nil
	case "get_articles_by_tag":
		if argString(args, "tag") == "" {
			return "tag argument is required", true, nil
		}
		return s.toolSearchNews(ctx, args, settings, 0)
	default:
		return fmt.Sprintf("unknown tool: %s", name), true, nil
	}
}

func (s *Server) toolSearchNews(ctx context.Context, args map[string]any, settings RuntimeSettings, defaultHours int) (string, bool, *RPCError) {
	limit, rpcErr := resolveBoundedLimit(ctx, args, 20)
	if rpcErr != nil {
		return "", true, rpcErr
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
		return fmt.Sprintf("query error: %v", err), true, nil
	}

	out := formatMCPArticles(items, settings.AllowContent)
	payload, _ := json.MarshalIndent(map[string]any{
		"total_matched": total,
		"returned":      len(out),
		"articles":      out,
	}, "", "  ")
	return string(payload), false, nil
}

func formatMCPArticles(items []model.ScraperResult, allowContent bool) []map[string]any {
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
			"tags_detail": extractTagDetails(it.ResultTags),
		}
		if it.AITitle != "" {
			entry["ai_title"] = it.AITitle
		}
		if it.AISummary != "" {
			entry["ai_summary"] = it.AISummary
		}
		if it.TranslatedTitle != "" {
			entry["translated_title"] = it.TranslatedTitle
		}
		if it.TranslatedSummary != "" {
			entry["translated_summary"] = it.TranslatedSummary
		}
		if it.SourceLanguage != "" {
			entry["source_language"] = it.SourceLanguage
		}
		if allowContent && it.Content != "" {
			snippet := it.Content
			if len([]rune(snippet)) > 400 {
				snippet = string([]rune(snippet)[:400]) + "..."
			}
			entry["content_excerpt"] = snippet
		}
		out = append(out, entry)
	}
	return out
}

func (s *Server) toolGetDailyDigest(ctx context.Context, args map[string]any, settings RuntimeSettings) (string, bool, *RPCError) {
	limit, rpcErr := resolveBoundedLimit(ctx, args, 20)
	if rpcErr != nil {
		return "", true, rpcErr
	}
	now := time.Now()
	targetDate := now.Format("2006-01-02")
	if rawDate := argString(args, "date"); rawDate != "" {
		parsed, err := time.ParseInLocation("2006-01-02", rawDate, now.Location())
		if err != nil {
			return "invalid date format, expected YYYY-MM-DD", true, nil
		}
		targetDate = rawDate
		now = parsed
	}
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	enforce, allowedIDs, _ := moduleWhitelistFromContext(ctx)
	items, total, err := s.scraperRepo.MCPQueryNews(repository.MCPNewsQueryParams{
		Source:           argString(args, "source"),
		Since:            &startOfDay,
		Until:            &endOfDay,
		Limit:            limit,
		EnforceWhitelist: enforce,
		AllowedModuleIDs: allowedIDs,
	})
	if err != nil {
		return fmt.Sprintf("query error: %v", err), true, nil
	}
	out := formatMCPArticles(items, settings.AllowContent)
	payload, _ := json.MarshalIndent(map[string]any{
		"date":          targetDate,
		"total_matched": total,
		"returned":      len(out),
		"articles":      out,
	}, "", "  ")
	return string(payload), false, nil
}

func (s *Server) toolGetNewsStats(ctx context.Context, args map[string]any) (string, bool) {
	hours := argInt(args, "hours", 24)
	if hours <= 0 {
		hours = 24
	}
	since := time.Now().Add(-time.Duration(hours) * time.Hour)
	enforce, allowedIDs, _ := moduleWhitelistFromContext(ctx)
	stats, err := s.scraperRepo.MCPGetStats(since, enforce, allowedIDs)
	if err != nil {
		return fmt.Sprintf("stats error: %v", err), true
	}
	payload, _ := json.MarshalIndent(map[string]any{
		"window_hours":   hours,
		"total_articles": stats.TotalArticles,
		"by_module":      stats.ByModule,
		"top_tags":       stats.TopTags,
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
		"tags_detail": extractTagDetails(rec.ResultTags),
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
				kws := make([]string, 0, len(t.Keywords))
				for _, k := range t.Keywords {
					if kw := strings.TrimSpace(k.Keyword); kw != "" {
						kws = append(kws, kw)
					}
				}
				tags = append(tags, map[string]any{
					"id":       t.ID,
					"name":     t.Name,
					"keywords": kws,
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
	out := make([]string, 0, len(tags)*2)
	seen := make(map[string]bool)
	appendUnique := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" || seen[v] {
			return
		}
		seen[v] = true
		out = append(out, v)
	}
	for _, rt := range tags {
		if rt.Tag != nil && rt.Tag.Name != "" {
			appendUnique(rt.Tag.Name)
		}
		for _, kw := range repository.ExtractResultTagKeywords(rt) {
			appendUnique(kw)
		}
	}
	return out
}

func extractTagDetails(tags []model.ScraperResultTag) []map[string]any {
	if len(tags) == 0 {
		return []map[string]any{}
	}
	out := make([]map[string]any, 0, len(tags))
	for _, rt := range tags {
		if rt.Tag == nil || rt.Tag.Name == "" {
			continue
		}
		gName := ""
		if rt.Tag.Group != nil {
			gName = rt.Tag.Group.Name
		}
		out = append(out, map[string]any{
			"group":      gName,
			"tag":        rt.Tag.Name,
			"confidence": rt.Confidence,
			"provider":   rt.Provider,
			"keywords":   repository.ExtractResultTagKeywords(rt),
		})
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
