package model

import "time"

type UserPushSubscription struct {
	ID                   uint               `gorm:"primaryKey" json:"id"`
	UserID               uint               `gorm:"not null;index" json:"user_id"`
	User                 *User              `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE;" json:"-"`
	Name                 string             `gorm:"size:128;not null;default:''" json:"name"`
	PushModuleID         string             `gorm:"size:128;not null;index" json:"push_module_id"`
	PushModule           *Module            `gorm:"foreignKey:PushModuleID;references:ID;constraint:OnDelete:CASCADE;" json:"-"`
	ThemeID              *string            `gorm:"size:128;index" json:"theme_id,omitempty"`
	Enabled              bool               `gorm:"default:false;not null" json:"enabled"`
	Target               string             `gorm:"size:255" json:"target"`
	CronExpr             string             `gorm:"size:64;default:'';not null" json:"cron_expr,omitempty"`
	DigestTitle          string             `gorm:"size:128" json:"digest_title"`
	MaxItems             int                `gorm:"default:25;not null" json:"max_items"`
	LookbackHours        int                `gorm:"default:24;not null" json:"lookback_hours"`
	ShowTags             bool               `gorm:"default:true;not null" json:"show_tags"`
	ShowSummary          bool               `gorm:"default:true;not null" json:"show_summary"`
	ShowAuthor           bool               `gorm:"default:true;not null" json:"show_author"`
	UseAITitle           bool               `gorm:"default:false;not null" json:"use_ai_title"`
	UseTranslatedTitle   bool               `gorm:"default:false;not null" json:"use_translated_title"`
	UseAISummary         bool               `gorm:"default:false;not null" json:"use_ai_summary"`
	UseTranslatedSummary bool               `gorm:"default:false;not null" json:"use_translated_summary"`
	CollapseLongContent  bool               `gorm:"default:false;not null" json:"collapse_long_content"`
	MaxContentLength     int                `gorm:"default:200;not null" json:"max_content_length"`
	MaxImageCount        int                `gorm:"default:3;not null" json:"max_image_count"`
	LastPushedAt         *time.Time         `json:"last_pushed_at,omitempty"`
	Channels             []UserPushChannel  `gorm:"foreignKey:SubscriptionID;constraint:OnDelete:CASCADE;" json:"channels,omitempty"`
	Schedules            []UserPushSchedule `gorm:"foreignKey:SubscriptionID;constraint:OnDelete:CASCADE;" json:"schedules,omitempty"`
	Sources              []UserPushSource   `gorm:"foreignKey:SubscriptionID;constraint:OnDelete:CASCADE;" json:"sources,omitempty"`
	CreatedAt            time.Time          `json:"created_at"`
	UpdatedAt            time.Time          `json:"updated_at"`
}

func (UserPushSubscription) TableName() string {
	return "user_push_subscriptions"
}

type UserPushSchedule struct {
	ID             uint                  `gorm:"primaryKey" json:"id"`
	SubscriptionID uint                  `gorm:"not null;uniqueIndex:idx_push_sched_unique" json:"subscription_id"`
	Subscription   *UserPushSubscription `gorm:"foreignKey:SubscriptionID;references:ID;constraint:OnDelete:CASCADE;" json:"-"`
	TimeOfDay      string                `gorm:"size:5;not null;uniqueIndex:idx_push_sched_unique" json:"time_of_day"`
	Frequency      string                `gorm:"size:16;default:daily;not null;uniqueIndex:idx_push_sched_unique" json:"frequency"`
}

func (UserPushSchedule) TableName() string {
	return "user_push_schedules"
}

type UserPushChannel struct {
	SubscriptionID uint                  `gorm:"primaryKey" json:"subscription_id"`
	Subscription   *UserPushSubscription `gorm:"foreignKey:SubscriptionID;references:ID;constraint:OnDelete:CASCADE;" json:"-"`
	PushModuleID   string                `gorm:"primaryKey;size:128" json:"push_module_id"`
	ConfigJSON     string                `gorm:"type:text;default:'';not null" json:"-"`
}

func (UserPushChannel) TableName() string {
	return "user_push_channels"
}

type UserPushSource struct {
	SubscriptionID        uint                `gorm:"primaryKey" json:"subscription_id"`
	ScraperModuleID       string              `gorm:"primaryKey;size:128" json:"scraper_module_id"`
	OverrideGlobal        bool                `gorm:"default:false;not null" json:"override_global"`
	MaxItemsOverride      int                 `gorm:"default:0;not null" json:"max_items_override"`
	LookbackHoursOverride int                 `gorm:"default:0;not null" json:"lookback_hours_override"`
	ShowTags              bool                `gorm:"default:true;not null" json:"show_tags"`
	ShowSummary           bool                `gorm:"default:true;not null" json:"show_summary"`
	ShowAuthor            bool                `gorm:"default:true;not null" json:"show_author"`
	UseAITitle            bool                `gorm:"default:false;not null" json:"use_ai_title"`
	UseTranslatedTitle    bool                `gorm:"default:false;not null" json:"use_translated_title"`
	UseAISummary          bool                `gorm:"default:false;not null" json:"use_ai_summary"`
	UseTranslatedSummary  bool                `gorm:"default:false;not null" json:"use_translated_summary"`
	CollapseLongContent   bool                `gorm:"default:false;not null" json:"collapse_long_content"`
	MaxContentLength      int                 `gorm:"default:200;not null" json:"max_content_length"`
	MaxImageCount         int                 `gorm:"default:3;not null" json:"max_image_count"`
	SummaryOnly           bool                `gorm:"default:false;not null" json:"summary_only"`
	TagMatchMode          string              `gorm:"size:16;default:any;not null" json:"tag_match_mode"`
	Tags                  []UserPushSourceTag `gorm:"-" json:"tags,omitempty"`
}

func (UserPushSource) TableName() string {
	return "user_push_sources"
}

type UserPushSourceTag struct {
	SubscriptionID  uint                  `gorm:"primaryKey;not null" json:"subscription_id"`
	Subscription    *UserPushSubscription `gorm:"foreignKey:SubscriptionID;references:ID;constraint:OnDelete:CASCADE;" json:"-"`
	ScraperModuleID string                `gorm:"primaryKey;size:128;not null" json:"scraper_module_id"`
	TagID           uint                  `gorm:"primaryKey;not null" json:"tag_id"`
	Tag             *Tag                  `gorm:"foreignKey:TagID;references:ID;constraint:OnDelete:CASCADE;" json:"-"`
}

func (UserPushSourceTag) TableName() string {
	return "user_push_source_tags"
}

type PushDeliveryLog struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       *uint     `gorm:"index" json:"user_id,omitempty"`
	PushModuleID string    `gorm:"size:128;not null;index" json:"push_module_id"`
	Recipient    string    `gorm:"size:255;not null" json:"recipient"`
	Status       string    `gorm:"size:32;not null;index" json:"status"`
	ItemCount    int       `gorm:"default:0;not null" json:"item_count"`
	ErrorCode    string    `gorm:"size:128" json:"error_code,omitempty"`
	Details      string    `gorm:"type:text" json:"details,omitempty"`
	CreatedAt    time.Time `gorm:"index;not null" json:"created_at"`
}

func (PushDeliveryLog) TableName() string {
	return "push_delivery_logs"
}
