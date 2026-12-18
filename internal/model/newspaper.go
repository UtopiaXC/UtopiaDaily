package model

import "time"

type NewspaperModuleConfig struct {
	ModuleID             string    `gorm:"primaryKey;size:128" json:"module_id"`
	Module               *Module   `gorm:"foreignKey:ModuleID;references:ID;constraint:OnDelete:CASCADE;" json:"-"`
	Visible              bool      `gorm:"default:true;not null" json:"visible"`
	OverrideGlobal       bool      `gorm:"default:false;not null" json:"override_global"`
	LookbackDaysOverride int       `gorm:"default:0;not null" json:"lookback_days_override"`
	MaxItemsOverride     int       `gorm:"default:0;not null" json:"max_items_override"`
	ShowTags             bool      `gorm:"default:true;not null" json:"show_tags"`
	ShowSummary          bool      `gorm:"default:false;not null" json:"show_summary"`
	ShowAuthor           bool      `gorm:"default:true;not null" json:"show_author"`
	UseAITitle           bool      `gorm:"default:false;not null" json:"use_ai_title"`
	UseTranslatedTitle   bool      `gorm:"default:false;not null" json:"use_translated_title"`
	UseAISummary         bool      `gorm:"default:false;not null" json:"use_ai_summary"`
	UseTranslatedSummary bool      `gorm:"default:false;not null" json:"use_translated_summary"`
	CollapseLongContent  bool      `gorm:"default:false;not null" json:"collapse_long_content"`
	MaxContentLength     int       `gorm:"default:200;not null" json:"max_content_length"`
	MaxImageCount        int       `gorm:"default:3;not null" json:"max_image_count"`
	SummaryOnly          bool      `gorm:"default:false;not null" json:"summary_only"`
	TagMatchMode         string    `gorm:"size:16;default:any;not null" json:"tag_match_mode"`
	SortOrder            int       `gorm:"default:0;not null" json:"sort_order"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func (NewspaperModuleConfig) TableName() string {
	return "newspaper_module_configs"
}

type NewspaperModuleTag struct {
	ModuleID string  `gorm:"primaryKey;size:128" json:"module_id"`
	Module   *Module `gorm:"foreignKey:ModuleID;references:ID;constraint:OnDelete:CASCADE;" json:"-"`
	TagID    uint    `gorm:"primaryKey" json:"tag_id"`
	Tag      *Tag    `gorm:"foreignKey:TagID;references:ID;constraint:OnDelete:CASCADE;" json:"-"`
}

func (NewspaperModuleTag) TableName() string {
	return "newspaper_module_tags"
}
