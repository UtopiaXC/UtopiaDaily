package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/UtopiaXC/UtopiaDaily/internal/store"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestStoreServiceCheckUpdates(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&model.StoreRepository{}, &model.StoreInstallation{}, &model.Module{}, &model.Theme{}); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}

	idx := store.StoreIndex{
		SchemaVersion: 1,
		Items: []store.StoreItem{
			{ID: "bangumi_anime", Kind: store.KindScraper, Name: "Bangumi", Version: "0.0.2", DownloadURL: "https://example.com/b.zip"},
			{ID: "rss_feed", Kind: store.KindScraper, Name: "RSS", Version: "0.0.1", DownloadURL: "https://example.com/r.zip"},
			{ID: "modern", Kind: store.KindNewspaperTheme, Name: "Modern", Version: "0.0.2", DownloadURL: "https://example.com/m.zip"},
		},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(idx)
	}))
	defer srv.Close()

	storeRepo := repository.NewStoreRepository(db)
	modRepo := repository.NewModuleRepository(db)
	themeRepo := repository.NewThemeRepository(db)

	if err := storeRepo.CreateRepository(&model.StoreRepository{
		Name:      "Test Repo",
		URL:       srv.URL + "/store.json",
		Enabled:   true,
		Priority:  10,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}); err != nil {
		t.Fatalf("create repo failed: %v", err)
	}

	// Simulate bangumi_anime installed at 0.0.1 via StoreInstallation, and modern installed externally on disk at 0.0.1
	if err := storeRepo.SaveInstallation(&model.StoreInstallation{
		PackageID:        "bangumi_anime",
		Kind:             store.KindScraper,
		InstalledVersion: "0.0.1",
		InstalledAt:      time.Now(),
		UpdatedAt:        time.Now(),
	}); err != nil {
		t.Fatalf("save install failed: %v", err)
	}
	if err := db.Create(&model.Theme{
		ID:      "modern",
		Kind:    model.ThemeKindNewspaper,
		NameKey: "Modern",
		Source:  model.ThemeSourceExternal,
		Version: "0.0.1",
		Enabled: true,
	}).Error; err != nil {
		t.Fatalf("seed theme failed: %v", err)
	}

	svc := NewStoreService(storeRepo, modRepo, themeRepo, nil, nil, nil, nil)
	res, err := svc.CheckUpdates(context.Background(), nil, true)
	if err != nil {
		t.Fatalf("CheckUpdates failed: %v", err)
	}
	if res.UpdateCount != 2 {
		t.Fatalf("expected 2 updates, got %d (%+v)", res.UpdateCount, res)
	}
	if res.CountsByKind[store.KindScraper] != 1 || res.CountsByKind[store.KindNewspaperTheme] != 1 {
		t.Fatalf("unexpected counts_by_kind: %+v", res.CountsByKind)
	}
	if res.CheckedAt == nil {
		t.Fatalf("expected non-nil CheckedAt after store update check")
	}

	// Upgrade bangumi_anime installation to 0.0.2 and ensure cached catalog recomputes live count cleanly
	if err := storeRepo.SaveInstallation(&model.StoreInstallation{
		PackageID:        "bangumi_anime",
		Kind:             store.KindScraper,
		InstalledVersion: "0.0.2",
		InstalledAt:      time.Now(),
		UpdatedAt:        time.Now(),
	}); err != nil {
		t.Fatalf("update install failed: %v", err)
	}
	res2, err := svc.CheckUpdates(context.Background(), nil, false)
	if err != nil {
		t.Fatalf("CheckUpdates cached failed: %v", err)
	}
	if res2.UpdateCount != 1 || res2.CountsByKind[store.KindScraper] != 0 || res2.CountsByKind[store.KindNewspaperTheme] != 1 {
		t.Fatalf("unexpected updated counts_by_kind: %+v", res2)
	}
}
