package i18n

import (
	"testing"
	"testing/fstest"
)

func TestModuleResetPreservesThemeLocales(t *testing.T) {
	mockFS := fstest.MapFS{
		"languages.json": {Data: []byte(`[{"code":"en_US","name":"English"},{"code":"zh_CN","name":"简体中文"}]`)},
		"en_US.json":     {Data: []byte(`{"common.ok":"OK"}`)},
		"zh_CN.json":     {Data: []byte(`{"common.ok":"确定"}`)},
	}

	asm, err := NewAssembler(mockFS)
	if err != nil {
		t.Fatalf("NewAssembler failed: %v", err)
	}

	asm.ResetThemes()
	asm.RegisterThemeLocales("theme_push_classic", map[string]map[string]string{
		"zh_CN": {"theme.push_classic.name": "经典报刊摘要"},
		"en_US": {"theme.push_classic.name": "Classic Editorial Digest"},
	})
	asm.Rebuild()

	// Simulating ModuleRegistry.ReloadAll() calling ResetModules()
	asm.ResetModules()
	asm.RegisterModuleLocales("smtp_pusher", map[string]map[string]string{
		"zh_CN": {"module.smtp_pusher.name": "SMTP 邮件推送"},
		"en_US": {"module.smtp_pusher.name": "SMTP Email Push"},
	})
	asm.Rebuild()

	zh := asm.Bundle("zh_CN")
	if zh["theme.push_classic.name"] != "经典报刊摘要" {
		t.Fatalf("expected theme locale preserved after ResetModules, got %q", zh["theme.push_classic.name"])
	}
	if zh["module.smtp_pusher.name"] != "SMTP 邮件推送" {
		t.Fatalf("expected module locale present, got %q", zh["module.smtp_pusher.name"])
	}
}
