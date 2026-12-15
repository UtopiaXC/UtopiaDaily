package service

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/UtopiaXC/UtopiaDaily/internal/config"
	"github.com/UtopiaXC/UtopiaDaily/internal/event"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/module/registry"
	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/i18n"
	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/runner"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func buildTestPluginZip(t *testing.T, id string, runtimeName string, entryName string, entryCode string) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	manifest, _ := json.Marshal(map[string]any{
		"id":      id,
		"kind":    "scraper",
		"runtime": runtimeName,
		"entry":   entryName,
		"version": "0.0.1",
		"author":  "Test",
		"tasks": []map[string]any{
			{"key": "fetch", "default_cron": "0 */2 * * *", "default_enabled": false},
		},
	})
	w1, err := zw.Create(id + "/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w1.Write(manifest)

	w2, err := zw.Create(id + "/" + entryName)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w2.Write([]byte(entryCode))

	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:])
}

func TestStoreServiceInstallRollsBackOnTestFailure(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&model.StoreRepository{},
		&model.StoreInstallation{},
		&model.Module{},
		&model.ModuleConfig{},
		&model.ModuleConfigItem{},
		&model.ScheduleJob{},
		&model.SystemConfig{},
	); err != nil {
		t.Fatal(err)
	}

	tmpDir := t.TempDir()
	pluginsDir := filepath.Join(tmpDir, "plugins")
	themesDir := filepath.Join(tmpDir, "themes")
	cacheDir := filepath.Join(tmpDir, "cache")

	zipBytes, zipSHA := buildTestPluginZip(
		t,
		"failing_scraper",
		"node",
		"main.js",
		`process.stdout.write(JSON.stringify({status:"error", message:"intentional self-test failure"}) + "\n");`,
	)

	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/store.json":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"schema_version": 1,
				"items": []map[string]any{
					{
						"id":           "failing_scraper",
						"kind":         "scraper",
						"name":         "Failing Scraper",
						"version":      "0.0.1",
						"runtime":      "node",
						"download_url": srvURL + "/failing.zip",
						"sha256":       zipSHA,
					},
				},
			})
		case "/failing.zip":
			_, _ = w.Write(zipBytes)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL

	storeRepo := repository.NewStoreRepository(db)
	modRepo := repository.NewModuleRepository(db)
	cfgRepo := repository.NewConfigRepository(db)
	scraperRepo := repository.NewScraperRepository(db)

	repoRec := &model.StoreRepository{
		Name:    "Test Store",
		URL:     srvURL + "/store.json",
		Enabled: true,
	}
	if err := storeRepo.CreateRepository(repoRec); err != nil {
		t.Fatal(err)
	}

	asm, err := i18n.NewAssembler(os.DirFS(tmpDir), cacheDir)
	if err != nil {
		// Create empty base locale fallback dir if NewAssembler requires an existing dir; ignore otherwise
		t.Logf("i18n assembler init notice: %v", err)
	}
	reg := registry.NewRegistry(pluginsDir, runner.NewLocalPluginRunner(0), asm)
	bus := event.NewBus()
	cfg := &config.Config{
		Storage: config.StorageConfig{
			PluginsDir: pluginsDir,
			ThemesDir:  themesDir,
			CacheDir:   cacheDir,
		},
	}

	scraperSvc := NewScraperService(reg, modRepo, scraperRepo, cfgRepo, nil, bus)
	storeSvc := NewStoreService(storeRepo, modRepo, nil, scraperSvc, nil, cfg, bus)

	_, installErr := storeSvc.InstallPackage(context.Background(), StoreInstallInput{
		RepositoryID: repoRec.ID,
		PackageID:    "failing_scraper",
		Kind:         "scraper",
	})
	if installErr == nil {
		t.Fatal("expected InstallPackage to fail when plugin TestConfig fails")
	}

	targetDir := filepath.Join(pluginsDir, "scrapers", "failing_scraper")
	if _, statErr := os.Stat(targetDir); !os.IsNotExist(statErr) {
		t.Fatalf("expected rolled-back target directory %s to be deleted", targetDir)
	}
	if _, ok := reg.GetScraper("failing_scraper"); ok {
		t.Fatal("expected rolled-back plugin to be absent from registry")
	}
}
