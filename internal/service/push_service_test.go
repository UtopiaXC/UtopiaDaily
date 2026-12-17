package service

import (
	"testing"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/config"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
)

func TestValidateAndBuildSchedules(t *testing.T) {
	svc := &PushService{}
	quotas := UserPushQuotasDTO{
		MaxTasks:           5,
		MaxSchedules:       3,
		MinIntervalMinutes: 30,
	}

	t.Run("accepts valid non-conflicting schedules", func(t *testing.T) {
		in := []PushScheduleDTO{
			{TimeOfDay: "08:00", Frequency: "daily"},
			{TimeOfDay: "08:30", Frequency: "daily"},
			{TimeOfDay: "20:00", Frequency: "weekdays"},
		}
		got, err := svc.validateAndBuildSchedules(in, quotas)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 3 {
			t.Fatalf("expected 3 schedules, got %d", len(got))
		}
	})

	t.Run("allows close times when frequencies do not overlap", func(t *testing.T) {
		in := []PushScheduleDTO{
			{TimeOfDay: "09:00", Frequency: "weekdays"},
			{TimeOfDay: "09:10", Frequency: "weekends"},
		}
		got, err := svc.validateAndBuildSchedules(in, quotas)
		if err != nil {
			t.Fatalf("unexpected error for disjoint weekday/weekend schedules: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("expected 2 schedules, got %d", len(got))
		}
	})

	t.Run("rejects exceeding max schedules quota", func(t *testing.T) {
		in := []PushScheduleDTO{
			{TimeOfDay: "07:00", Frequency: "daily"},
			{TimeOfDay: "09:00", Frequency: "daily"},
			{TimeOfDay: "12:00", Frequency: "daily"},
			{TimeOfDay: "15:00", Frequency: "daily"},
		}
		if _, err := svc.validateAndBuildSchedules(in, quotas); err == nil {
			t.Fatal("expected quota error, got nil")
		}
	})

	t.Run("rejects interval smaller than minimum", func(t *testing.T) {
		in := []PushScheduleDTO{
			{TimeOfDay: "08:00", Frequency: "daily"},
			{TimeOfDay: "08:20", Frequency: "weekdays"},
		}
		if _, err := svc.validateAndBuildSchedules(in, quotas); err == nil {
			t.Fatal("expected min interval error, got nil")
		}
	})

	t.Run("rejects midnight wrap-around interval smaller than minimum", func(t *testing.T) {
		in := []PushScheduleDTO{
			{TimeOfDay: "23:50", Frequency: "daily"},
			{TimeOfDay: "00:10", Frequency: "daily"},
		}
		if _, err := svc.validateAndBuildSchedules(in, quotas); err == nil {
			t.Fatal("expected midnight wrap-around min interval error, got nil")
		}
	})

	t.Run("rejects invalid time format", func(t *testing.T) {
		in := []PushScheduleDTO{
			{TimeOfDay: "25:99", Frequency: "daily"},
		}
		if _, err := svc.validateAndBuildSchedules(in, quotas); err == nil {
			t.Fatal("expected invalid time format error, got nil")
		}
	})
}

func TestMultiChannelAndPerSourceDisplayHelpers(t *testing.T) {
	t.Run("normalizePushModuleIDs deduplicates and preserves order", func(t *testing.T) {
		got := normalizePushModuleIDs(UserPushSubscriptionDTO{
			PushModuleID:  "smtp_pusher",
			PushModuleIDs: []string{" telegram_pusher ", "smtp_pusher", "telegram_pusher", ""},
		})
		if len(got) != 2 || got[0] != "telegram_pusher" || got[1] != "smtp_pusher" {
			t.Fatalf("unexpected channels: %#v", got)
		}

		fallback := normalizePushModuleIDs(UserPushSubscriptionDTO{PushModuleID: "bark_pusher"})
		if len(fallback) != 1 || fallback[0] != "bark_pusher" {
			t.Fatalf("unexpected fallback: %#v", fallback)
		}
	})

	t.Run("subscriptionChannelIDs reads channels and falls back cleanly", func(t *testing.T) {
		got := subscriptionChannelIDs(model.UserPushSubscription{
			PushModuleID: "smtp_pusher",
			Channels: []model.UserPushChannel{
				{PushModuleID: "smtp_pusher"},
				{PushModuleID: "dingtalk_pusher"},
			},
		})
		if len(got) != 2 || got[0] != "smtp_pusher" || got[1] != "dingtalk_pusher" {
			t.Fatalf("unexpected subscription channels: %#v", got)
		}
	})

	t.Run("toDigestArticleWithDisplay honors showTags, showSummary, showAuthor and independent translation flags", func(t *testing.T) {
		now := time.Now().UTC()
		res := model.ScraperResult{
			Title:             "Original Title",
			Summary:           "Original Summary",
			Content:           "Full body text",
			Author:            "Alice",
			Source:            "FeedSource",
			FromURL:           "https://example.com/1",
			AITitle:           "AI Title",
			AISummary:         "AI Summary",
			TranslatedTitle:   "翻译标题",
			TranslatedSummary: "翻译摘要",
			DatetimeReleased:  now,
			ResultTags: []model.ScraperResultTag{
				{Tag: &model.Tag{Name: "Tech"}},
			},
		}

		hidden := toDigestArticleWithDisplay(res, false, false, false, false, false, true, false, true)
		if len(hidden.Tags) != 0 {
			t.Fatalf("expected tags hidden, got %#v", hidden.Tags)
		}
		if hidden.Author != "" {
			t.Fatalf("expected author hidden, got %q", hidden.Author)
		}
		if hidden.Title != "翻译标题" {
			t.Fatalf("expected translated title independently selected, got %q", hidden.Title)
		}

		shown := toDigestArticleWithDisplay(res, false, true, true, true, true, false, true, false)
		if len(shown.Tags) != 1 || shown.Tags[0] != "Tech" || shown.Author != "Alice" || shown.Title != "AI Title" || shown.Summary != "AI Summary" {
			t.Fatalf("unexpected shown digest article: %#v", shown)
		}
	})

	t.Run("newspaper_visibility is removed from system config schema", func(t *testing.T) {
		for _, spec := range config.SystemFieldRegistry() {
			if spec.Key == "newspaper_visibility" {
				t.Fatal("newspaper_visibility should be removed from schema")
			}
		}
	})
}
