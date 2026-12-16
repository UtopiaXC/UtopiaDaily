package model

import "time"

type MCPToken struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	UserID      uint       `gorm:"not null;index" json:"user_id"`
	User        *User      `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE;" json:"-"`
	Name        string     `gorm:"size:128;not null" json:"name"`
	TokenHash   string     `gorm:"size:64;not null;uniqueIndex" json:"-"`
	TokenPrefix string     `gorm:"size:24;not null" json:"token_prefix"`
	RawToken    string     `gorm:"size:128" json:"-"`
	IsEnabled   bool       `gorm:"default:true;not null" json:"is_enabled"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (MCPToken) TableName() string {
	return "mcp_tokens"
}
