package repository

import (
	"fmt"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PushSourceRuleInput struct {
	ScraperModuleID       string
	OverrideGlobal        bool
	MaxItemsOverride      int
	LookbackHoursOverride int
	ShowTags              bool
	ShowSummary           bool
	ShowAuthor            bool
	UseAITitle            bool
	UseTranslatedTitle    bool
	UseAISummary          bool
	UseTranslatedSummary  bool
	CollapseLongContent   bool
	MaxContentLength      int
	MaxImageCount         int
	SummaryOnly           bool
	TagMatchMode          string
	TagIDs                []uint
}

type PushScheduleInput struct {
	TimeOfDay string
	Frequency string
}

type PushChannelInput struct {
	PushModuleID string
	ConfigJSON   string
}

type PushRepository struct {
	db *gorm.DB
}

func NewPushRepository(db *gorm.DB) *PushRepository {
	return &PushRepository{db: db}
}

func (r *PushRepository) populateSourceTags(subs []model.UserPushSubscription) {
	if len(subs) == 0 {
		return
	}
	subIDs := make([]uint, 0, len(subs))
	for _, s := range subs {
		subIDs = append(subIDs, s.ID)
	}
	var allTags []model.UserPushSourceTag
	if err := r.db.Where("subscription_id IN ?", subIDs).Find(&allTags).Error; err != nil || len(allTags) == 0 {
		return
	}
	byKey := make(map[string][]model.UserPushSourceTag)
	for _, t := range allTags {
		key := sourceTagKey(t.SubscriptionID, t.ScraperModuleID)
		byKey[key] = append(byKey[key], t)
	}
	for i := range subs {
		for j := range subs[i].Sources {
			key := sourceTagKey(subs[i].ID, subs[i].Sources[j].ScraperModuleID)
			subs[i].Sources[j].Tags = byKey[key]
		}
	}
}

func sourceTagKey(subID uint, modID string) string {
	return fmt.Sprintf("%d:%s", subID, modID)
}

func (r *PushRepository) CountByUser(userID uint) (int64, error) {
	var cnt int64
	err := r.db.Model(&model.UserPushSubscription{}).Where("user_id = ?", userID).Count(&cnt).Error
	return cnt, err
}

func (r *PushRepository) ListByUser(userID uint) ([]model.UserPushSubscription, error) {
	var subs []model.UserPushSubscription
	err := r.db.Preload("Channels").Preload("Schedules", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("time_of_day ASC, id ASC")
	}).Preload("Sources").Where("user_id = ?", userID).Order("id ASC").Find(&subs).Error
	if err == nil {
		r.populateSourceTags(subs)
	}
	return subs, err
}

func (r *PushRepository) GetByID(id uint) (*model.UserPushSubscription, error) {
	var sub model.UserPushSubscription
	if err := r.db.Preload("Channels").Preload("Schedules", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("time_of_day ASC, id ASC")
	}).Preload("Sources").Where("id = ?", id).First(&sub).Error; err != nil {
		return nil, err
	}
	tmp := []model.UserPushSubscription{sub}
	r.populateSourceTags(tmp)
	return &tmp[0], nil
}

func (r *PushRepository) GetByIDAndUser(userID, subID uint) (*model.UserPushSubscription, error) {
	var sub model.UserPushSubscription
	if err := r.db.Preload("Channels").Preload("Schedules", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("time_of_day ASC, id ASC")
	}).Preload("Sources").Where("id = ? AND user_id = ?", subID, userID).First(&sub).Error; err != nil {
		return nil, err
	}
	tmp := []model.UserPushSubscription{sub}
	r.populateSourceTags(tmp)
	return &tmp[0], nil
}

func (r *PushRepository) GetByUserAndModule(userID uint, pushModuleID string) (*model.UserPushSubscription, error) {
	var sub model.UserPushSubscription
	if err := r.db.Preload("Channels").Preload("Schedules").Preload("Sources").Where("user_id = ? AND push_module_id = ?", userID, pushModuleID).Order("id ASC").First(&sub).Error; err != nil {
		return nil, err
	}
	tmp := []model.UserPushSubscription{sub}
	r.populateSourceTags(tmp)
	return &tmp[0], nil
}

func (r *PushRepository) CreateSubscription(sub *model.UserPushSubscription, channels []PushChannelInput, schedules []PushScheduleInput, sources []PushSourceRuleInput) error {
	now := time.Now().UTC()
	return r.db.Transaction(func(tx *gorm.DB) error {
		sub.ID = 0
		sub.Channels = nil
		sub.CreatedAt = now
		sub.UpdatedAt = now
		if err := tx.Create(sub).Error; err != nil {
			return err
		}
		if err := replacePushChannels(tx, sub.ID, channels); err != nil {
			return err
		}
		if err := replacePushSchedules(tx, sub.ID, schedules); err != nil {
			return err
		}
		return replacePushSourceRules(tx, sub.ID, sources)
	})
}

func (r *PushRepository) UpdateSubscription(userID uint, sub *model.UserPushSubscription, channels []PushChannelInput, schedules []PushScheduleInput, sources []PushSourceRuleInput) error {
	now := time.Now().UTC()
	return r.db.Transaction(func(tx *gorm.DB) error {
		var existing model.UserPushSubscription
		if err := tx.Where("id = ? AND user_id = ?", sub.ID, userID).First(&existing).Error; err != nil {
			return err
		}
		sub.UserID = userID
		sub.CreatedAt = existing.CreatedAt
		sub.UpdatedAt = now
		if err := tx.Model(&existing).Updates(map[string]any{
			"name":                   sub.Name,
			"push_module_id":         sub.PushModuleID,
			"theme_id":               sub.ThemeID,
			"enabled":                sub.Enabled,
			"target":                 sub.Target,
			"cron_expr":              sub.CronExpr,
			"digest_title":           sub.DigestTitle,
			"max_items":              sub.MaxItems,
			"lookback_hours":         sub.LookbackHours,
			"show_tags":              sub.ShowTags,
			"show_summary":           sub.ShowSummary,
			"show_author":            sub.ShowAuthor,
			"use_ai_title":           sub.UseAITitle,
			"use_translated_title":   sub.UseTranslatedTitle,
			"use_ai_summary":         sub.UseAISummary,
			"use_translated_summary": sub.UseTranslatedSummary,
			"collapse_long_content":  sub.CollapseLongContent,
			"max_content_length":     sub.MaxContentLength,
			"max_image_count":        sub.MaxImageCount,
			"updated_at":             now,
		}).Error; err != nil {
			return err
		}
		if err := replacePushChannels(tx, existing.ID, channels); err != nil {
			return err
		}
		if err := replacePushSchedules(tx, existing.ID, schedules); err != nil {
			return err
		}
		return replacePushSourceRules(tx, existing.ID, sources)
	})
}

func replacePushChannels(tx *gorm.DB, subID uint, channels []PushChannelInput) error {
	if err := tx.Where("subscription_id = ?", subID).Delete(&model.UserPushChannel{}).Error; err != nil {
		return err
	}
	for _, ch := range channels {
		if ch.PushModuleID == "" {
			continue
		}
		rec := model.UserPushChannel{
			SubscriptionID: subID,
			PushModuleID:   ch.PushModuleID,
			ConfigJSON:     ch.ConfigJSON,
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&rec).Error; err != nil {
			return err
		}
	}
	return nil
}

func replacePushSchedules(tx *gorm.DB, subID uint, schedules []PushScheduleInput) error {
	if err := tx.Where("subscription_id = ?", subID).Delete(&model.UserPushSchedule{}).Error; err != nil {
		return err
	}
	for _, sc := range schedules {
		if sc.TimeOfDay == "" {
			continue
		}
		freq := sc.Frequency
		if freq == "" {
			freq = "daily"
		}
		rec := model.UserPushSchedule{
			SubscriptionID: subID,
			TimeOfDay:      sc.TimeOfDay,
			Frequency:      freq,
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&rec).Error; err != nil {
			return err
		}
	}
	return nil
}

func replacePushSourceRules(tx *gorm.DB, subID uint, sources []PushSourceRuleInput) error {
	if err := tx.Where("subscription_id = ?", subID).Delete(&model.UserPushSourceTag{}).Error; err != nil {
		return err
	}
	if err := tx.Where("subscription_id = ?", subID).Delete(&model.UserPushSource{}).Error; err != nil {
		return err
	}
	for _, src := range sources {
		if src.ScraperModuleID == "" {
			continue
		}
		matchMode := src.TagMatchMode
		if matchMode != "all" {
			matchMode = "any"
		}
		rec := model.UserPushSource{
			SubscriptionID:        subID,
			ScraperModuleID:       src.ScraperModuleID,
			OverrideGlobal:        src.OverrideGlobal,
			MaxItemsOverride:      src.MaxItemsOverride,
			LookbackHoursOverride: src.LookbackHoursOverride,
			ShowTags:              src.ShowTags,
			ShowSummary:           src.ShowSummary,
			ShowAuthor:            src.ShowAuthor,
			UseAITitle:            src.UseAITitle,
			UseTranslatedTitle:    src.UseTranslatedTitle,
			UseAISummary:          src.UseAISummary,
			UseTranslatedSummary:  src.UseTranslatedSummary,
			CollapseLongContent:   src.CollapseLongContent,
			MaxContentLength:      src.MaxContentLength,
			MaxImageCount:         src.MaxImageCount,
			SummaryOnly:           src.SummaryOnly,
			TagMatchMode:          matchMode,
		}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&rec).Error; err != nil {
			return err
		}
		for _, tid := range src.TagIDs {
			if tid == 0 {
				continue
			}
			tagRec := model.UserPushSourceTag{
				SubscriptionID:  subID,
				ScraperModuleID: src.ScraperModuleID,
				TagID:           tid,
			}
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&tagRec).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *PushRepository) DeleteSubscription(userID, subID uint) error {
	return r.db.Where("id = ? AND user_id = ?", subID, userID).Delete(&model.UserPushSubscription{}).Error
}

func (r *PushRepository) ListEnabledSubscriptions() ([]model.UserPushSubscription, error) {
	var subs []model.UserPushSubscription
	err := r.db.Preload("Channels").Preload("Schedules", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("time_of_day ASC, id ASC")
	}).Preload("Sources").Preload("User").Where("enabled = ?", true).Order("id ASC").Find(&subs).Error
	if err == nil {
		r.populateSourceTags(subs)
	}
	return subs, err
}

func (r *PushRepository) MarkPushed(subID uint) error {
	now := time.Now().UTC()
	return r.db.Model(&model.UserPushSubscription{}).Where("id = ?", subID).Updates(map[string]any{
		"last_pushed_at": now,
		"updated_at":     now,
	}).Error
}

func (r *PushRepository) CreateDeliveryLog(entry *model.PushDeliveryLog) error {
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}
	return r.db.Create(entry).Error
}

func (r *PushRepository) ListDeliveryLogs(limit int) ([]model.PushDeliveryLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var logs []model.PushDeliveryLog
	err := r.db.Order("created_at DESC, id DESC").Limit(limit).Find(&logs).Error
	return logs, err
}

func (r *PushRepository) ListDeliveryLogsByUser(userID uint, limit int) ([]model.PushDeliveryLog, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var logs []model.PushDeliveryLog
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC, id DESC").Limit(limit).Find(&logs).Error
	return logs, err
}
