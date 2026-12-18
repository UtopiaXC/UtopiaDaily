package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/config"
	"github.com/UtopiaXC/UtopiaDaily/internal/event"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/netutil"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestProxyServiceGlobalFallbackAndModuleOverride(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.NetworkProxy{}, &model.Module{}, &model.SystemConfig{}); err != nil {
		t.Fatal(err)
	}

	proxyRepo := repository.NewProxyRepository(db)
	modRepo := repository.NewModuleRepository(db)
	cfgRepo := repository.NewConfigRepository(db)
	proxySvc := NewProxyService(proxyRepo, modRepo, event.NewBus())
	proxySvc.AttachConfigRepository(cfgRepo)

	globalPx, err := proxySvc.Create(ProxyInput{
		Name:     "Global Node",
		ProxyURL: "http://127.0.0.1:7890",
	})
	if err != nil {
		t.Fatalf("create global proxy failed: %v", err)
	}
	modPx, err := proxySvc.Create(ProxyInput{
		Name:     "Module Node",
		ProxyURL: "socks5://127.0.0.1:1080",
	})
	if err != nil {
		t.Fatalf("create module proxy failed: %v", err)
	}

	// Select globalPx as global outbound proxy
	if err := cfgRepo.Set("global_proxy_id", "1"); err != nil {
		t.Fatal(err)
	}

	globalCtx := proxySvc.ResolveContextForGlobal(context.Background())
	gotGlobal, ok := netutil.ProxyConfigFromContext(globalCtx)
	if !ok || !gotGlobal.Enabled || gotGlobal.URL != globalPx.ProxyURL {
		t.Fatalf("expected global proxy %q, got ok=%v cfg=%+v", globalPx.ProxyURL, ok, gotGlobal)
	}

	// Module without dedicated proxy falls back to global proxy
	_ = db.Create(&model.Module{ID: "m_inherit", Kind: "scraper"}).Error
	inheritCtx := proxySvc.ResolveContextForModuleID(context.Background(), "m_inherit")
	gotInherit, ok := netutil.ProxyConfigFromContext(inheritCtx)
	if !ok || gotInherit.URL != globalPx.ProxyURL {
		t.Fatalf("expected inherited global proxy %q, got ok=%v cfg=%+v", globalPx.ProxyURL, ok, gotInherit)
	}

	// Module with dedicated proxy uses its own override
	_ = db.Create(&model.Module{ID: "m_override", Kind: "scraper", ProxyID: &modPx.ID}).Error
	overCtx := proxySvc.ResolveContextForModuleID(context.Background(), "m_override")
	gotOver, ok := netutil.ProxyConfigFromContext(overCtx)
	if !ok || gotOver.URL != modPx.ProxyURL {
		t.Fatalf("expected module override proxy %q, got ok=%v cfg=%+v", modPx.ProxyURL, ok, gotOver)
	}

	// Deleting the active global proxy resets global_proxy_id back to "0"
	if err := proxySvc.Delete(globalPx.ID); err != nil {
		t.Fatalf("delete global proxy failed: %v", err)
	}
	val, _ := cfgRepo.Get("global_proxy_id")
	if val != "0" {
		t.Fatalf("expected global_proxy_id reset to 0 after deletion, got %q", val)
	}
}

func TestConfigServicePopulatesGlobalProxyOptions(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.SystemConfig{}, &model.NetworkProxy{}, &model.Module{}); err != nil {
		t.Fatal(err)
	}
	cfgRepo := repository.NewConfigRepository(db)
	proxyRepo := repository.NewProxyRepository(db)
	modRepo := repository.NewModuleRepository(db)
	proxySvc := NewProxyService(proxyRepo, modRepo, nil)
	_, err = proxySvc.Create(ProxyInput{Name: "Tokyo", ProxyURL: "http://127.0.0.1:7890"})
	if err != nil {
		t.Fatal(err)
	}

	cfgSvc := NewConfigService(cfgRepo, nil, nil, nil, nil, nil, &config.Config{})
	cfgSvc.AttachProxyService(proxySvc)

	items, err := cfgSvc.ListSystemConfigs(map[string]bool{"system": true})
	if err != nil {
		t.Fatalf("ListSystemConfigs failed: %v", err)
	}
	var found bool
	for _, item := range items {
		if item.Key == "global_proxy_id" {
			found = true
			if len(item.Options) < 2 {
				t.Fatalf("expected global_proxy_id to have none + Tokyo option, got %+v", item.Options)
			}
			if item.Options[0].Value != "0" || !strings.Contains(item.Options[1].Label, "Tokyo") {
				t.Fatalf("unexpected global_proxy_id options: %+v", item.Options)
			}
		}
	}
	if !found {
		t.Fatal("expected global_proxy_id in system config tab")
	}
}

func TestPushDigestBodyCollapseThresholds(t *testing.T) {
	longText := strings.Repeat("a", 250)

	artLen := toDigestArticleWithCollapse(model.ScraperResult{
		Title:   "Long Post",
		Content: longText,
	}, false, true, true, true, false, false, false, false, true, 200, 2)
	if !artLen.BodyCollapsed || artLen.CollapsedPreview == "" {
		t.Fatalf("expected BodyCollapsed=true for 250-char article, got %+v", artLen)
	}

	imgMarkdown := "intro ![1](https://a.test/1.png) ![2](https://a.test/2.png) ![3](https://a.test/3.png)"
	artImgs := toDigestArticleWithCollapse(model.ScraperResult{
		Title:   "Image Post",
		Content: imgMarkdown,
	}, false, true, true, true, false, false, false, false, true, 200, 2)
	if !artImgs.BodyCollapsed || artImgs.ImageCount != 3 {
		t.Fatalf("expected BodyCollapsed=true and ImageCount=3, got collapsed=%v count=%d", artImgs.BodyCollapsed, artImgs.ImageCount)
	}

	// Zero max length disables length trigger, keeping image trigger only
	artNoCollapse := toDigestArticleWithCollapse(model.ScraperResult{
		Title:   "Text Only",
		Content: longText + " ![1](https://a.test/1.png)",
	}, false, true, true, true, false, false, false, false, true, 0, 3)
	if artNoCollapse.BodyCollapsed {
		t.Fatalf("expected length trigger disabled when MaxContentLength=0, got collapsed=true")
	}
}

func TestModuleTimeoutResolutionAndOverride(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.SystemConfig{}, &model.Module{}, &model.NetworkProxy{}); err != nil {
		t.Fatal(err)
	}
	cfgRepo := repository.NewConfigRepository(db)
	modRepo := repository.NewModuleRepository(db)

	mod := &model.Module{ID: "slow_scraper", Kind: "scraper"}
	if err := db.Create(mod).Error; err != nil {
		t.Fatal(err)
	}

	// Default 30s when unset
	if got := resolveModuleExecutionTimeout(cfgRepo, mod); got != 30*time.Second {
		t.Fatalf("expected default 30s timeout, got %v", got)
	}

	// Global override in system config
	if err := cfgRepo.Set("task_timeout_seconds", "90"); err != nil {
		t.Fatal(err)
	}
	if got := resolveModuleExecutionTimeout(cfgRepo, mod); got != 90*time.Second {
		t.Fatalf("expected global 90s timeout, got %v", got)
	}

	// Per-module override takes precedence over global
	svc := NewScraperService(nil, modRepo, nil, cfgRepo, nil, nil)
	custom := 240
	if err := svc.SetModuleTimeout("slow_scraper", &custom); err != nil {
		t.Fatalf("SetModuleTimeout failed: %v", err)
	}
	updated, err := modRepo.GetByID("slow_scraper")
	if err != nil {
		t.Fatal(err)
	}
	if got := resolveModuleExecutionTimeout(cfgRepo, updated); got != 240*time.Second {
		t.Fatalf("expected module 240s timeout override, got %v", got)
	}

	// Resetting to nil falls back to global setting
	if err := svc.SetModuleTimeout("slow_scraper", nil); err != nil {
		t.Fatalf("SetModuleTimeout reset failed: %v", err)
	}
	resetMod, _ := modRepo.GetByID("slow_scraper")
	if got := resolveModuleExecutionTimeout(cfgRepo, resetMod); got != 90*time.Second {
		t.Fatalf("expected fallback to 90s global timeout after reset, got %v", got)
	}
}

func TestNewspaperServiceGroupsTopLevelByModule(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&model.Module{},
		&model.SystemConfig{},
		&model.NewspaperModuleConfig{},
		&model.NewspaperModuleTag{},
		&model.ScraperResult{},
		&model.ScraperResultAttachment{},
		&model.ScraperResultTag{},
		&model.Tag{},
		&model.TagGroup{},
	); err != nil {
		t.Fatal(err)
	}
	cfgRepo := repository.NewConfigRepository(db)
	modRepo := repository.NewModuleRepository(db)
	newsRepo := repository.NewNewspaperRepository(db)
	scraperRepo := repository.NewScraperRepository(db)
	cfgSvc := NewConfigService(cfgRepo, nil, nil, nil, nil, nil, &config.Config{})
	newsSvc := NewNewspaperService(scraperRepo, newsRepo, modRepo, cfgSvc)

	_ = db.Create(&model.Module{
		ID:      "bilibili_ranking_and_update",
		Kind:    "scraper",
		NameKey: "module.bilibili_ranking_and_update.name",
		Enabled: true,
	}).Error
	now := time.Now().UTC()
	_ = db.Create([]model.ScraperResult{
		{
			ModuleID:         "bilibili_ranking_and_update",
			Fingerprint:      "fp-1",
			Title:            "Video 1",
			Source:           "AuthorOne",
			Author:           "AuthorOne",
			DatetimeReleased: now,
			CreatedAt:        now,
		},
		{
			ModuleID:         "bilibili_ranking_and_update",
			Fingerprint:      "fp-2",
			Title:            "Video 2",
			Source:           "AuthorTwo",
			Author:           "AuthorTwo",
			DatetimeReleased: now.Add(-time.Minute),
			CreatedAt:        now,
		},
	}).Error

	resp, err := newsSvc.GetLatest("")
	if err != nil {
		t.Fatalf("GetLatest failed: %v", err)
	}
	if len(resp.SourceModules) != 1 || resp.SourceModules[0].ID != "bilibili_ranking_and_update" {
		t.Fatalf("expected 1 top-level source module, got %+v", resp.SourceModules)
	}
	if len(resp.News) != 2 || resp.News[0].ModuleName != "module.bilibili_ranking_and_update.name" {
		t.Fatalf("expected 2 news items carrying ModuleName, got %+v", resp.News)
	}
}
