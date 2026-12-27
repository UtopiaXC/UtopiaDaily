package registry

import (
	"testing"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

func TestReloadAllCoreMinimalBuiltins(t *testing.T) {
	reg := NewRegistry(t.TempDir(), nil, nil)
	if err := reg.ReloadAll(); err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if got := len(reg.ListScrapers()); got != 0 {
		t.Fatalf("expected 0 built-in scrapers, got %d", got)
	}
	pushers := reg.ListPushers()
	if len(pushers) != 1 || pushers[0].Meta().ID != "smtp_pusher" {
		t.Fatalf("expected only smtp_pusher built-in, got %d", len(pushers))
	}
	if pushers[0].Meta().Version != "0.0.2" || module.DefaultVersion != "0.0.1" {
		t.Fatalf("expected smtp_pusher version 0.0.2 and default 0.0.1, got module=%s default=%s", pushers[0].Meta().Version, module.DefaultVersion)
	}
}
