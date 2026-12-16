package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/database"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupTestMCPServer(t *testing.T) *Server {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Discard,
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := database.AutoMigrate(db); err != nil {
		t.Fatalf("automigrate: %v", err)
	}

	mod := model.Module{
		ID:      "bangumi_daily",
		Kind:    model.ModuleKindScraper,
		Source:  model.ModuleSourceBuiltin,
		NameKey: "Bangumi Daily",
		Version: "1.0.0",
		Enabled: true,
	}
	if err := db.Create(&mod).Error; err != nil {
		t.Fatalf("create module: %v", err)
	}

	prof := model.TagProfile{Name: "Default", IsDefault: true}
	if err := db.Create(&prof).Error; err != nil {
		t.Fatalf("create profile: %v", err)
	}
	grp := model.TagGroup{ProfileID: prof.ID, Name: "Topic"}
	if err := db.Create(&grp).Error; err != nil {
		t.Fatalf("create group: %v", err)
	}
	tagAnime := model.Tag{GroupID: grp.ID, Name: "Anime"}
	if err := db.Create(&tagAnime).Error; err != nil {
		t.Fatalf("create tag: %v", err)
	}

	now := time.Now()
	art := model.ScraperResult{
		ModuleID:         "bangumi_daily",
		Fingerprint:      "fp-bangumi-1",
		Title:            "Episode 12 Updated Today",
		Summary:          "Seasonal anime episode 12 aired on schedule.",
		Source:           "Bangumi Daily",
		FromURL:          "https://bangumi.tv/subject/1",
		Content:          "Full release notes for Episode 12.",
		DatetimeReleased: now.Add(-2 * time.Hour),
		CreatedAt:        now,
	}
	if err := db.Create(&art).Error; err != nil {
		t.Fatalf("create article: %v", err)
	}
	if err := db.Create(&model.ScraperResultTag{
		ResultID:   art.ID,
		TagID:      tagAnime.ID,
		Confidence: 0.95,
		Provider:   "llm",
	}).Error; err != nil {
		t.Fatalf("create article tag: %v", err)
	}

	kwJapan := model.TagKeyword{TagID: tagAnime.ID, Keyword: "日本", IsPreset: true}
	if err := db.Create(&kwJapan).Error; err != nil {
		t.Fatalf("create keyword: %v", err)
	}
	if err := db.Create(&model.ScraperResultTagKeyword{
		ResultID:  art.ID,
		TagID:     tagAnime.ID,
		KeywordID: kwJapan.ID,
		CreatedAt: now,
	}).Error; err != nil {
		t.Fatalf("create article tag keyword: %v", err)
	}

	return NewServer(
		repository.NewScraperRepository(db),
		repository.NewClassificationRepository(db),
		repository.NewModuleRepository(db),
		repository.NewConfigRepository(db),
	)
}

func TestMCPServerProtocolAndTools(t *testing.T) {
	srv := setupTestMCPServer(t)
	ctx := context.Background()

	t.Run("initialize returns server info and tools capability", func(t *testing.T) {
		resp, isNotif := srv.HandleRequest(ctx, []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
		if isNotif || resp == nil || resp.Error != nil {
			t.Fatalf("unexpected initialize response: %+v, notif=%v", resp, isNotif)
		}
		resMap, ok := resp.Result.(map[string]any)
		if !ok || resMap["protocolVersion"] != ProtocolVersion {
			t.Fatalf("unexpected protocolVersion: %+v", resp.Result)
		}
	})

	t.Run("notifications/initialized returns notification flag", func(t *testing.T) {
		resp, isNotif := srv.HandleRequest(ctx, []byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`))
		if !isNotif || resp != nil {
			t.Fatalf("expected notification without response, got resp=%+v isNotif=%v", resp, isNotif)
		}
	})

	t.Run("tools/list exposes all 8 news tools", func(t *testing.T) {
		resp, _ := srv.HandleRequest(ctx, []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
		if resp == nil || resp.Error != nil {
			t.Fatalf("tools/list failed: %+v", resp)
		}
		resMap := resp.Result.(map[string]any)
		tools := resMap["tools"].([]ToolDefinition)
		if len(tools) != 8 {
			t.Fatalf("expected 8 tools, got %d", len(tools))
		}
	})

	t.Run("search_news finds tagged anime updates", func(t *testing.T) {
		req := `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"search_news","arguments":{"query":"Episode 12","tag":"Anime","hours":24}}}`
		resp, _ := srv.HandleRequest(ctx, []byte(req))
		if resp == nil || resp.Error != nil {
			t.Fatalf("search_news RPC error: %+v", resp)
		}
		raw, _ := json.Marshal(resp.Result)
		text := string(raw)
		if !strings.Contains(text, "Episode 12 Updated Today") || !strings.Contains(text, "Bangumi Daily") {
			t.Fatalf("expected article in search_news output, got %s", text)
		}
	})

	t.Run("list_news_sources returns registered scrapers", func(t *testing.T) {
		req := `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"list_news_sources","arguments":{}}}`
		resp, _ := srv.HandleRequest(ctx, []byte(req))
		if resp == nil || resp.Error != nil {
			t.Fatalf("list_news_sources RPC error: %+v", resp)
		}
		raw, _ := json.Marshal(resp.Result)
		if !strings.Contains(string(raw), "bangumi_daily") {
			t.Fatalf("expected bangumi_daily in sources output, got %s", string(raw))
		}
	})

	t.Run("list_news_tags returns classification profiles and tags", func(t *testing.T) {
		req := `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"list_news_tags","arguments":{}}}`
		resp, _ := srv.HandleRequest(ctx, []byte(req))
		if resp == nil || resp.Error != nil {
			t.Fatalf("list_news_tags RPC error: %+v", resp)
		}
		raw, _ := json.Marshal(resp.Result)
		if !strings.Contains(string(raw), "Anime") {
			t.Fatalf("expected Anime tag in list_news_tags output, got %s", string(raw))
		}
	})

	t.Run("get_daily_digest and get_articles_by_tag and get_news_stats work", func(t *testing.T) {
		today := time.Now().Format("2006-01-02")
		digestReq := `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"get_daily_digest","arguments":{"date":"` + today + `"}}}`
		if resp, _ := srv.HandleRequest(ctx, []byte(digestReq)); resp == nil || resp.Error != nil {
			t.Fatalf("get_daily_digest RPC error: %+v", resp)
		}
		statsReq := `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"get_news_stats","arguments":{"hours":24}}}`
		respStats, _ := srv.HandleRequest(ctx, []byte(statsReq))
		if respStats == nil || respStats.Error != nil {
			t.Fatalf("get_news_stats RPC error: %+v", respStats)
		}
		rawStats, _ := json.Marshal(respStats.Result)
		if !strings.Contains(string(rawStats), "bangumi_daily") {
			t.Fatalf("expected bangumi_daily in stats output, got %s", string(rawStats))
		}
		tagReq := `{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"get_articles_by_tag","arguments":{"tag":"Anime"}}}`
		respTag, _ := srv.HandleRequest(ctx, []byte(tagReq))
		if respTag == nil || respTag.Error != nil {
			t.Fatalf("get_articles_by_tag RPC error: %+v", respTag)
		}
		rawTag, _ := json.Marshal(respTag.Result)
		if !strings.Contains(string(rawTag), "Episode 12 Updated Today") {
			t.Fatalf("expected Episode 12 article in get_articles_by_tag output, got %s", string(rawTag))
		}
		l3Req := `{"jsonrpc":"2.0","id":801,"method":"tools/call","params":{"name":"get_articles_by_tag","arguments":{"tag":"日本"}}}`
		respL3, _ := srv.HandleRequest(ctx, []byte(l3Req))
		if respL3 == nil || respL3.Error != nil {
			t.Fatalf("get_articles_by_tag level-3 RPC error: %+v", respL3)
		}
		rawL3, _ := json.Marshal(respL3.Result)
		if !strings.Contains(string(rawL3), "Episode 12 Updated Today") || !strings.Contains(string(rawL3), "日本") {
			t.Fatalf("expected Level-3 keyword search match and output, got %s", string(rawL3))
		}
	})

	t.Run("role quota rejects excessive limit with ErrCodeQuotaExceeded", func(t *testing.T) {
		qCtx := WithRoleQuota(ctx, 50)
		req := `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"search_news","arguments":{"limit":51}}}`
		resp, _ := srv.HandleRequest(qCtx, []byte(req))
		if resp == nil || resp.Error == nil || resp.Error.Code != ErrCodeQuotaExceeded {
			t.Fatalf("expected ErrCodeQuotaExceeded (-32029), got %+v", resp)
		}
	})
}
