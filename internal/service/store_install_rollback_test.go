package service

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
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

func assertAPIErrorCode(t *testing.T, err error, expectedCode string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected APIError with code %s, got nil", expectedCode)
	}
	var apiErr *common.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *common.APIError(%s), got %T (%v)", expectedCode, err, err)
	}
	if apiErr.Code != expectedCode {
		t.Fatalf("expected APIError code %s, got %s (%v)", expectedCode, apiErr.Code, apiErr)
	}
}

func TestStoreServiceInstallSucceedsWithoutConnectivityAndUninstallCleansUp(t *testing.T) {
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
	schedSvc := NewScheduleService(modRepo, NewTaskDispatcher(scraperSvc, nil))

	res, installErr := storeSvc.InstallPackage(context.Background(), StoreInstallInput{
		RepositoryID: repoRec.ID,
		PackageID:    "failing_scraper",
		Kind:         "scraper",
	})
	if installErr != nil {
		t.Fatalf("expected InstallPackage to succeed without connectivity check, got: %v", installErr)
	}
	if res == nil || res.PackageID != "failing_scraper" {
		t.Fatalf("unexpected install result: %+v", res)
	}

	targetDir := filepath.Join(pluginsDir, "scrapers", "failing_scraper")
	if _, statErr := os.Stat(targetDir); statErr != nil {
		t.Fatalf("expected installed target directory %s to exist, got: %v", targetDir, statErr)
	}
	if _, ok := reg.GetScraper("failing_scraper"); !ok {
		t.Fatal("expected installed plugin to be present in registry")
	}

	modRec, err := modRepo.GetByID("failing_scraper")
	if err != nil {
		t.Fatalf("expected module record in db: %v", err)
	}
	if modRec.Enabled {
		t.Fatal("expected newly installed module to start disabled")
	}

	// Running a task while disabled must be rejected
	_, runErr := scraperSvc.RunTaskDetailed(context.Background(), "failing_scraper", "fetch")
	assertAPIErrorCode(t, runErr, common.ErrModuleNotEnabled)

	// Scheduling a job while module is disabled must be rejected
	jobs, err := modRepo.ListScheduleJobs()
	if err != nil || len(jobs) != 1 {
		t.Fatalf("expected 1 schedule job synced, got len=%d err=%v", len(jobs), err)
	}
	schedErr := schedSvc.UpdateJob(jobs[0].ID, "0 */2 * * *", true)
	assertAPIErrorCode(t, schedErr, common.ErrModuleNotEnabled)

	trigErr := schedSvc.TriggerJob(context.Background(), jobs[0].ID)
	assertAPIErrorCode(t, trigErr, common.ErrModuleNotEnabled)

	// Enabling the module runs connectivity self-test and rejects failure
	enableErr := scraperSvc.EnableModule(context.Background(), "failing_scraper")
	assertAPIErrorCode(t, enableErr, common.ErrModuleTestFailed)

	// Uninstalling cleans disk, installation record, module record, and schedule job
	if err := storeSvc.UninstallPackage("failing_scraper", "scraper"); err != nil {
		t.Fatalf("UninstallPackage failed: %v", err)
	}
	if _, statErr := os.Stat(targetDir); !os.IsNotExist(statErr) {
		t.Fatalf("expected uninstalled directory %s to be deleted", targetDir)
	}
	if _, ok := reg.GetScraper("failing_scraper"); ok {
		t.Fatal("expected uninstalled plugin to be removed from registry")
	}
	if _, err := modRepo.GetByID("failing_scraper"); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected module record deleted on uninstall, got err=%v", err)
	}
	remJobs, _ := modRepo.ListScheduleJobs()
	if len(remJobs) != 0 {
		t.Fatalf("expected schedule jobs cascade-deleted on uninstall, got %d", len(remJobs))
	}
}

func TestReconcileMissingModulesRemovesOrphanedExternalModules(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.Module{}, &model.ScheduleJob{}); err != nil {
		t.Fatal(err)
	}
	modRepo := repository.NewModuleRepository(db)
	if err := db.Create(&model.Module{
		ID:      "orphan_ext",
		Kind:    "scraper",
		Source:  model.ModuleSourceExternal,
		Enabled: false,
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.ScheduleJob{
		ModuleID: "orphan_ext",
		TaskKey:  "fetch",
		CronExpr: "0 * * * *",
	}).Error; err != nil {
		t.Fatal(err)
	}

	if err := modRepo.ReconcileMissingModules(map[string]bool{}); err != nil {
		t.Fatalf("ReconcileMissingModules failed: %v", err)
	}
	if _, err := modRepo.GetByID("orphan_ext"); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected missing external module to be deleted, got %v", err)
	}
	jobs, _ := modRepo.ListScheduleJobs()
	if len(jobs) != 0 {
		t.Fatalf("expected orphaned schedule jobs deleted, got %d", len(jobs))
	}
}
