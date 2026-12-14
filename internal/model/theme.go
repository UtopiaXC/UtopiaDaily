package model

import "time"

const (
	ThemeKindNewspaper = "newspaper"
	ThemeKindPush      = "push"

	ThemeSourceBuiltin  = "builtin"
	ThemeSourceExternal = "external"
)

type Theme struct {
	ID             string    `gorm:"primaryKey;size:128" json:"theme_id"`
	Kind           string    `gorm:"size:32;not null;index" json:"kind"`
	Source         string    `gorm:"size:32;not null;index" json:"source"`
	NameKey        string    `gorm:"size:128;not null" json:"name"`
	DescriptionKey string    `gorm:"size:255" json:"description"`
	Version        string    `gorm:"size:32;not null" json:"version"`
	Author         string    `gorm:"size:64" json:"author"`
	PreviewPath    string    `gorm:"size:255" json:"preview_path,omitempty"`
	Enabled        bool      `gorm:"default:true;not null" json:"enabled"`
	IsDefault      bool      `gorm:"default:false;not null" json:"is_default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (Theme) TableName() string {
	return "themes"
}

type ThemeConfig struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ThemeID     string    `gorm:"size:128;not null;uniqueIndex:idx_theme_config_key" json:"theme_id"`
	Theme       *Theme    `gorm:"foreignKey:ThemeID;references:ID;constraint:OnDelete:CASCADE;" json:"-"`
	ConfigKey   string    `gorm:"size:128;not null;uniqueIndex:idx_theme_config_key" json:"config_key"`
	ScalarValue string    `gorm:"type:text" json:"scalar_value"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (ThemeConfig) TableName() string {
	return "theme_configs"
}

type ThemeChannelCompatibility struct {
	ThemeID      string `gorm:"primaryKey;size:128" json:"theme_id"`
	Theme        *Theme `gorm:"foreignKey:ThemeID;references:ID;constraint:OnDelete:CASCADE;" json:"-"`
	PushModuleID string `gorm:"primaryKey;size:128" json:"push_module_id"`
}

func (ThemeChannelCompatibility) TableName() string {
	return "theme_channel_compatibilities"
}
