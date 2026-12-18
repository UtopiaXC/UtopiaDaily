package service

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	"github.com/UtopiaXC/UtopiaDaily/internal/module/external"
	"github.com/UtopiaXC/UtopiaDaily/internal/module/registry"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type stubSlotModule struct {
	entryDir string
	executed string
	payload  map[string]any
	cfgVal   string
}

func (m *stubSlotModule) Meta() module.Metadata {
	return module.Metadata{
		ID:       "stub_slot_plugin",
		Kind:     module.KindScraper,
		Source:   module.SourceExternal,
		Runtime:  "python",
		Version:  "0.1.0",
		Author:   "tester",
		EntryDir: m.entryDir,
	}
}

func (m *stubSlotModule) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{
			Key:              "items",
			Type:             "array",
			DisplaySeparator: "|",
			ResolveAction:    "resolve_item",
			Actions: []module.FieldActionSpec{
				{Key: "import_all", Icon: "download", ResultMode: "merge_array"},
			},
		},
		{Key: "secret_token", Type: "password", Secret: true},
	}
}

func (m *stubSlotModule) Tasks() []module.TaskSpec {
	return nil
}

func (m *stubSlotModule) Locales() map[string]map[string]string {
	return nil
}

func (m *stubSlotModule) Scrape(context.Context, string, module.ConfigAccessor) ([]module.ScrapedItem, error) {
	return nil, nil
}

func (m *stubSlotModule) TestConfig(context.Context, module.ConfigAccessor) module.TestResult {
	return module.TestResult{Success: true}
}

func (m *stubSlotModule) ModuleActions() []module.ModuleActionSpec {
	return []module.ModuleActionSpec{
		{
			Key:        "qr_auth",
			Slot:       "header",
			Type:       "button",
			Action:     "start_qr",
			ResultMode: "qrcode",
			PollAction: "poll_qr",
		},
		{
			Key:     "widget",
			Slot:    "config_top",
			Type:    "ui",
			UIEntry: "ui/panel.html",
		},
	}
}

func (m *stubSlotModule) ExecuteAction(_ context.Context, actionKey string, cfg module.ConfigAccessor, payload map[string]any) (*module.ActionResult, error) {
	m.executed = actionKey
	m.payload = payload
	m.cfgVal = cfg.GetString("secret_token")
	return &module.ActionResult{
		Data: map[string]any{
			"status": "confirmed",
			"config_patch": map[string]any{
				"secret_token": "top-secret-cookie",
			},
		},
		Message: "ok",
	}, nil
}

func TestGenericSlotActionExecutionAndUIAssets(t *testing.T) {
	dir := t.TempDir()
	uiDir := filepath.Join(dir, "ui")
	if err := os.MkdirAll(uiDir, 0o755); err != nil {
		t.Fatalf("mkdir ui: %v", err)
	}
	if err := os.WriteFile(filepath.Join(uiDir, "panel.html"), []byte("<h1>Slot UI</h1>"), 0o644); err != nil {
		t.Fatalf("write panel.html: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "secret.txt"), []byte("do not leak"), 0o644); err != nil {
		t.Fatalf("write secret.txt: %v", err)
	}

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.Module{}, &model.ModuleConfig{}, &model.ModuleConfigItem{}, &model.ScheduleJob{}, &model.SystemConfig{}); err != nil {
		t.Fatalf("automigrate: %v", err)
	}

	modRepo := repository.NewModuleRepository(db)
	cfgRepo := repository.NewConfigRepository(db)
	reg := registry.NewRegistry("", nil, nil)
	stub := &stubSlotModule{entryDir: dir}
	reg.RegisterScraper(stub)

	if err := db.Create(&model.Module{
		ID:        "stub_slot_plugin",
		Kind:      module.KindScraper,
		Source:    module.SourceExternal,
		Runtime:   "python",
		Version:   "0.1.0",
		Enabled:   true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}).Error; err != nil {
		t.Fatalf("insert module: %v", err)
	}
	if err := modRepo.SaveConfigValues("stub_slot_plugin", stub.ConfigSchema(), map[string]any{
		"secret_token": "existing-db-secret",
	}); err != nil {
		t.Fatalf("save initial secret: %v", err)
	}

	svc := NewScraperService(reg, modRepo, nil, cfgRepo, nil, nil)

	// Verify detail exposes declared slots + field extensions
	detail, err := svc.GetModuleDetail("stub_slot_plugin")
	if err != nil {
		t.Fatalf("GetModuleDetail: %v", err)
	}
	if len(detail.Slots) != 2 {
		t.Fatalf("expected 2 slots, got %d", len(detail.Slots))
	}
	if detail.Slots[0].Slot != "header" || detail.Slots[0].Action != "start_qr" || detail.Slots[1].UIEntry != "ui/panel.html" {
		t.Fatalf("unexpected slot mapping: %+v", detail.Slots)
	}
	if detail.Config[0].DisplaySeparator != "|" || detail.Config[0].ResolveAction != "resolve_item" || len(detail.Config[0].Actions) != 1 {
		t.Fatalf("unexpected field slot metadata: %+v", detail.Config[0])
	}

	// Undeclared action must be rejected
	if _, err := svc.ExecuteAction(context.Background(), "stub_slot_plugin", "undeclared", ModuleActionRequest{}); err == nil {
		t.Fatalf("expected error for undeclared action")
	}

	// Declared poll/action executes with merged secret from DB and masks returned config_patch secrets
	res, err := svc.ExecuteAction(context.Background(), "stub_slot_plugin", "poll_qr", ModuleActionRequest{
		Config:  map[string]any{},
		Payload: map[string]any{"qrcode_key": "abc"},
	})
	if err != nil {
		t.Fatalf("ExecuteAction poll_qr: %v", err)
	}
	if stub.executed != "poll_qr" || stub.cfgVal != "existing-db-secret" {
		t.Fatalf("unexpected execution state: action=%s cfgVal=%s", stub.executed, stub.cfgVal)
	}
	patch, ok := res["config_patch"].(map[string]any)
	if !ok || patch["secret_token"] != "********" {
		t.Fatalf("expected masked secret in config_patch, got %#v", res["config_patch"])
	}
	rows, err := modRepo.GetConfigRows("stub_slot_plugin")
	if err != nil {
		t.Fatalf("GetConfigRows: %v", err)
	}
	var persisted string
	for _, r := range rows {
		if r.ConfigKey == "secret_token" {
			persisted = r.ScalarValue
		}
	}
	if persisted != "top-secret-cookie" {
		t.Fatalf("expected persisted updated secret, got %q", persisted)
	}

	// Verify plugin UI asset serving & path traversal restriction
	data, _, err := svc.ResolvePluginUIAsset(module.KindScraper, "stub_slot_plugin", "ui/panel.html")
	if err != nil || string(data) != "<h1>Slot UI</h1>" {
		t.Fatalf("ResolvePluginUIAsset valid path failed: %v, data=%q", err, string(data))
	}
	if _, _, err := svc.ResolvePluginUIAsset(module.KindScraper, "stub_slot_plugin", "../secret.txt"); err == nil {
		t.Fatalf("expected error for path outside ui/ dir")
	} else if apiErr, ok := err.(*common.APIError); !ok || (apiErr.HTTPStatus != http.StatusNotFound && apiErr.HTTPStatus != http.StatusForbidden) {
		t.Fatalf("unexpected error for traversal: %v", err)
	}
}

func TestBilibiliManifestDeclaresDecoupledSlots(t *testing.T) {
	dir := filepath.Join("..", "..", "store", "scrapers", "bilibili_ranking_and_update")
	m, locales, err := external.LoadPluginDir(dir)
	if err != nil {
		t.Fatalf("LoadPluginDir bilibili: %v", err)
	}
	if len(m.Slots) == 0 || m.Slots[0].Slot != "header" || m.Slots[0].Action != "qr_login" || m.Slots[0].PollAction != "qr_poll" {
		t.Fatalf("expected bilibili qr slot in manifest, got %+v", m.Slots)
	}
	if locales["zh_CN"]["module.bilibili_ranking_and_update.slot.qr_login.label"] == "" {
		t.Fatalf("expected localized slot label in zh_CN")
	}
}

func TestModuleMultiselectAndLinkedOptionConfigs(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.Module{}, &model.ModuleConfig{}, &model.ModuleConfigItem{}); err != nil {
		t.Fatal(err)
	}
	modRepo := repository.NewModuleRepository(db)
	_ = db.Create(&model.Module{ID: "linked_test", Kind: module.KindScraper}).Error

	schema := []module.ConfigFieldSpec{
		{
			Key:          "sources",
			Type:         "multiselect",
			Options:      []string{"alpha", "beta"},
			DefaultItems: []string{"alpha"},
			ItemConfigs: []module.ConfigFieldSpec{
				{Key: "limit", Type: "int", DefaultValue: "10"},
				{Key: "token", Type: "password", Secret: true},
			},
			OptionConfigs: map[string][]module.ConfigFieldSpec{
				"beta": {
					{Key: "beta_flag", Type: "bool", DefaultValue: "false"},
				},
			},
		},
		{
			Key:           "keyword",
			Type:          "string",
			Suggestions:   []string{"news", "tech"},
			SuggestAction: "suggest_kw",
		},
	}

	if err := modRepo.SaveConfigValues("linked_test", schema, map[string]any{
		"sources": []string{"alpha", "beta"},
		"sources__options": map[string]any{
			"alpha": map[string]any{"limit": "25", "token": "secret-alpha"},
			"beta":  map[string]any{"limit": "5", "beta_flag": true},
		},
	}); err != nil {
		t.Fatalf("SaveConfigValues: %v", err)
	}

	// Re-saving with masked secret preserves original secret
	if err := modRepo.SaveConfigValues("linked_test", schema, map[string]any{
		"sources": []string{"alpha", "beta"},
		"sources__options": map[string]any{
			"alpha": map[string]any{"limit": "30", "token": "********"},
		},
	}); err != nil {
		t.Fatalf("SaveConfigValues masked preserve: %v", err)
	}

	rows, err := modRepo.GetConfigRows("linked_test")
	if err != nil {
		t.Fatal(err)
	}
	acc := repository.NewDBConfigAccessor(schema, rows, nil)
	if slice := acc.GetStringSlice("sources"); len(slice) != 2 || slice[0] != "alpha" || slice[1] != "beta" {
		t.Fatalf("expected multiselect slice [alpha beta], got %v", slice)
	}
	opts := acc.GetOptionConfigs("sources")
	if opts["alpha"]["limit"] != 30 || opts["alpha"]["token"] != "secret-alpha" {
		t.Fatalf("expected preserved alpha linked config, got %+v", opts["alpha"])
	}

	detail := buildModuleDetailView(&model.Module{ID: "linked_test"}, &linkedSchemaStub{schema: schema}, rows, nil)
	if detail.Config[0].OptionConfigValues["alpha"]["token"] != "********" {
		t.Fatalf("expected masked sub-secret in detail view, got %+v", detail.Config[0].OptionConfigValues)
	}
	if !fieldDeclaresAction(schema, "suggest_kw") {
		t.Fatalf("expected suggest_action to be recognized as declared action")
	}
}

type linkedSchemaStub struct {
	schema []module.ConfigFieldSpec
}

func (l *linkedSchemaStub) Meta() module.Metadata                  { return module.Metadata{ID: "linked_test"} }
func (l *linkedSchemaStub) ConfigSchema() []module.ConfigFieldSpec { return l.schema }
func (l *linkedSchemaStub) Tasks() []module.TaskSpec               { return nil }
func (l *linkedSchemaStub) Locales() map[string]map[string]string  { return nil }
