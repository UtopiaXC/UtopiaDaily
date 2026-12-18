package repository

import (
	"errors"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"gorm.io/gorm"
)

type NewspaperModuleConfigDTO struct {
	ModuleID             string `json:"module_id"`
	ModuleName           string `json:"module_name"`
	ModuleEnabled        bool   `json:"module_enabled"`
	Visible              bool   `json:"visible"`
	OverrideGlobal       bool   `json:"override_global"`
	LookbackDaysOverride int    `json:"lookback_days_override"`
	MaxItemsOverride     int    `json:"max_items_override"`
	ShowTags             bool   `json:"show_tags"`
	ShowSummary          bool   `json:"show_summary"`
	ShowAuthor           bool   `json:"show_author"`
	UseAITitle           bool   `json:"use_ai_title"`
	UseTranslatedTitle   bool   `json:"use_translated_title"`
	UseAISummary         bool   `json:"use_ai_summary"`
	UseTranslatedSummary bool   `json:"use_translated_summary"`
	CollapseLongContent  bool   `json:"collapse_long_content"`
	MaxContentLength     int    `json:"max_content_length"`
	MaxImageCount        int    `json:"max_image_count"`
	SummaryOnly          bool   `json:"summary_only"`
	TagMatchMode         string `json:"tag_match_mode"`
	TagIDs               []uint `json:"tag_ids"`
	SortOrder            int    `json:"sort_order"`
}

type NewspaperModuleConfigInput struct {
	ModuleID             string `json:"module_id"`
	Visible              bool   `json:"visible"`
	OverrideGlobal       bool   `json:"override_global"`
	LookbackDaysOverride int    `json:"lookback_days_override"`
	MaxItemsOverride     int    `json:"max_items_override"`
	ShowTags             *bool  `json:"show_tags"`
	ShowSummary          bool   `json:"show_summary"`
	ShowAuthor           *bool  `json:"show_author"`
	UseAITitle           bool   `json:"use_ai_title"`
	UseTranslatedTitle   bool   `json:"use_translated_title"`
	UseAISummary         bool   `json:"use_ai_summary"`
	UseTranslatedSummary bool   `json:"use_translated_summary"`
	CollapseLongContent  bool   `json:"collapse_long_content"`
	MaxContentLength     int    `json:"max_content_length"`
	MaxImageCount        int    `json:"max_image_count"`
	SummaryOnly          bool   `json:"summary_only"`
	TagMatchMode         string `json:"tag_match_mode"`
	TagIDs               []uint `json:"tag_ids"`
	SortOrder            int    `json:"sort_order"`
}

type NewspaperRepository struct {
	db *gorm.DB
}

func NewNewspaperRepository(db *gorm.DB) *NewspaperRepository {
	return &NewspaperRepository{db: db}
}

func (r *NewspaperRepository) ListModuleConfigs() ([]NewspaperModuleConfigDTO, error) {
	var modules []model.Module
	if err := r.db.Where("kind = ?", model.ModuleKindScraper).Order("source ASC, id ASC").Find(&modules).Error; err != nil {
		return nil, err
	}
	var cfgRows []model.NewspaperModuleConfig
	if err := r.db.Find(&cfgRows).Error; err != nil {
		return nil, err
	}
	cfgMap := make(map[string]model.NewspaperModuleConfig, len(cfgRows))
	for _, c := range cfgRows {
		cfgMap[c.ModuleID] = c
	}
	tagMap, err := r.GetModuleTagMap()
	if err != nil {
		return nil, err
	}

	out := make([]NewspaperModuleConfigDTO, 0, len(modules))
	for _, m := range modules {
		tagIDs := tagMap[m.ID]
		if tagIDs == nil {
			tagIDs = []uint{}
		}
		dto := NewspaperModuleConfigDTO{
			ModuleID:         m.ID,
			ModuleName:       m.NameKey,
			ModuleEnabled:    m.Enabled,
			Visible:          true,
			ShowTags:         true,
			ShowAuthor:       true,
			MaxContentLength: 200,
			MaxImageCount:    3,
			TagMatchMode:     "any",
			TagIDs:           tagIDs,
		}
		if c, ok := cfgMap[m.ID]; ok {
			dto.Visible = c.Visible
			dto.OverrideGlobal = c.OverrideGlobal
			dto.LookbackDaysOverride = c.LookbackDaysOverride
			dto.MaxItemsOverride = c.MaxItemsOverride
			dto.ShowTags = c.ShowTags
			dto.ShowSummary = c.ShowSummary
			dto.ShowAuthor = c.ShowAuthor
			dto.UseAITitle = c.UseAITitle
			dto.UseTranslatedTitle = c.UseTranslatedTitle
			dto.UseAISummary = c.UseAISummary
			dto.UseTranslatedSummary = c.UseTranslatedSummary
			dto.CollapseLongContent = c.CollapseLongContent
			if c.MaxContentLength >= 0 {
				dto.MaxContentLength = c.MaxContentLength
			}
			if c.MaxImageCount >= 0 {
				dto.MaxImageCount = c.MaxImageCount
			}
			dto.SummaryOnly = c.SummaryOnly
			if strings.ToLower(strings.TrimSpace(c.TagMatchMode)) == "all" {
				dto.TagMatchMode = "all"
			}
			dto.SortOrder = c.SortOrder
		}
		out = append(out, dto)
	}
	return out, nil
}

func (r *NewspaperRepository) GetModuleTagMap() (map[string][]uint, error) {
	var rows []model.NewspaperModuleTag
	if err := r.db.Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string][]uint)
	for _, row := range rows {
		out[row.ModuleID] = append(out[row.ModuleID], row.TagID)
	}
	return out, nil
}

func (r *NewspaperRepository) GetModuleConfigMap() (map[string]model.NewspaperModuleConfig, error) {
	var cfgRows []model.NewspaperModuleConfig
	if err := r.db.Find(&cfgRows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]model.NewspaperModuleConfig, len(cfgRows))
	for _, c := range cfgRows {
		out[c.ModuleID] = c
	}
	return out, nil
}

func (r *NewspaperRepository) SaveModuleConfigs(items []NewspaperModuleConfigInput) error {
	now := time.Now().UTC()
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, it := range items {
			if it.ModuleID == "" {
				continue
			}
			lookback := it.LookbackDaysOverride
			if lookback < 0 {
				lookback = 0
			}
			maxItems := it.MaxItemsOverride
			if maxItems < 0 {
				maxItems = 0
			}
			maxContentLen := it.MaxContentLength
			if maxContentLen < 0 {
				maxContentLen = 0
			}
			maxImageCount := it.MaxImageCount
			if maxImageCount < 0 {
				maxImageCount = 0
			}
			mode := strings.ToLower(strings.TrimSpace(it.TagMatchMode))
			if mode != "all" {
				mode = "any"
			}
			var existing model.NewspaperModuleConfig
			err := tx.Where("module_id = ?", it.ModuleID).First(&existing).Error
			showTags := true
			if it.ShowTags != nil {
				showTags = *it.ShowTags
			}
			showAuthor := true
			if it.ShowAuthor != nil {
				showAuthor = *it.ShowAuthor
			}
			values := map[string]any{
				"visible":                it.Visible,
				"override_global":        it.OverrideGlobal,
				"lookback_days_override": lookback,
				"max_items_override":     maxItems,
				"show_tags":              showTags,
				"show_summary":           it.ShowSummary,
				"show_author":            showAuthor,
				"use_ai_title":           it.UseAITitle,
				"use_translated_title":   it.UseTranslatedTitle,
				"use_ai_summary":         it.UseAISummary,
				"use_translated_summary": it.UseTranslatedSummary,
				"collapse_long_content":  it.CollapseLongContent,
				"max_content_length":     maxContentLen,
				"max_image_count":        maxImageCount,
				"summary_only":           it.SummaryOnly,
				"tag_match_mode":         mode,
				"sort_order":             it.SortOrder,
				"updated_at":             now,
			}
			if err != nil {
				if !errors.Is(err, gorm.ErrRecordNotFound) {
					return err
				}
				values["module_id"] = it.ModuleID
				if err := tx.Model(&model.NewspaperModuleConfig{}).Create(values).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Model(&model.NewspaperModuleConfig{}).Where("module_id = ?", it.ModuleID).Updates(values).Error; err != nil {
					return err
				}
			}
			if err := tx.Where("module_id = ?", it.ModuleID).Delete(&model.NewspaperModuleTag{}).Error; err != nil {
				return err
			}
			seenTags := make(map[uint]bool, len(it.TagIDs))
			for _, tid := range it.TagIDs {
				if tid == 0 || seenTags[tid] {
					continue
				}
				seenTags[tid] = true
				if err := tx.Create(&model.NewspaperModuleTag{
					ModuleID: it.ModuleID,
					TagID:    tid,
				}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}
