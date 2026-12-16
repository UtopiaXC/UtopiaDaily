package config

import (
	"testing"
	"time"
)

func TestDetectAndApplyTimezone(t *testing.T) {
	origLocal := time.Local
	defer func() {
		time.Local = origLocal
	}()

	t.Setenv("TZ", "Asia/Tokyo")
	if got := DetectDefaultTimezone(); got != "Asia/Tokyo" {
		t.Fatalf("expected Asia/Tokyo from TZ env, got %q", got)
	}

	loc, err := ApplyTimezone("Asia/Shanghai")
	if err != nil || loc == nil || loc.String() != "Asia/Shanghai" {
		t.Fatalf("ApplyTimezone(Asia/Shanghai) failed: loc=%v err=%v", loc, err)
	}
	if time.Local.String() != "Asia/Shanghai" {
		t.Fatalf("expected time.Local updated to Asia/Shanghai, got %s", time.Local.String())
	}

	if _, err := ApplyTimezone("Invalid/Nonexistent_Zone"); err == nil {
		t.Fatal("expected error for invalid IANA timezone")
	}
}
