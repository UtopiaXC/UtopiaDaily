package service

import "testing"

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
