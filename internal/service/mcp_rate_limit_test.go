package service

import (
	"testing"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestMCPServiceCheckRateLimit(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open memory sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&model.SystemConfig{}); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}
	cfgRepo := repository.NewConfigRepository(db)
	svc := NewMCPService(nil, cfgRepo, nil)

	if err := cfgRepo.Set("mcp_rate_limit_rpm", "2"); err != nil {
		t.Fatalf("set rate limit failed: %v", err)
	}

	if ok, limit, _ := svc.CheckRateLimit("user:1"); !ok || limit != 2 {
		t.Fatalf("expected 1st user:1 call allowed with limit 2, got ok=%v limit=%d", ok, limit)
	}
	if ok, _, _ := svc.CheckRateLimit("user:1"); !ok {
		t.Fatal("expected 2nd user:1 call allowed")
	}
	if ok, _, retryAfter := svc.CheckRateLimit("user:1"); ok || retryAfter < 1 {
		t.Fatalf("expected 3rd user:1 call blocked with retryAfter>=1, got ok=%v retryAfter=%d", ok, retryAfter)
	}

	// Independent bucket for user:2
	if ok, _, _ := svc.CheckRateLimit("user:2"); !ok {
		t.Fatal("expected 1st user:2 call allowed independently")
	}

	// 0 disables rate limiting
	if err := cfgRepo.Set("mcp_rate_limit_rpm", "0"); err != nil {
		t.Fatalf("disable rate limit failed: %v", err)
	}
	for i := 0; i < 5; i++ {
		if ok, limit, _ := svc.CheckRateLimit("user:1"); !ok || limit != 0 {
			t.Fatalf("expected unlimited calls when limit=0, failed at %d", i)
		}
	}
}
