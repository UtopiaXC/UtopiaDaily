package model

import "time"

// NetworkProxy represents a named outbound HTTP/HTTPS/SOCKS proxy server managed in system configuration.
type NetworkProxy struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:128;uniqueIndex;not null" json:"name"`
	Protocol    string    `gorm:"size:32;default:http;not null" json:"protocol"`
	ProxyURL    string    `gorm:"size:512;not null" json:"proxy_url"`
	NoProxy     string    `gorm:"size:1024;default:localhost,127.0.0.1,::1" json:"no_proxy"`
	Description string    `gorm:"size:255" json:"description"`
	Enabled     bool      `gorm:"default:true;not null" json:"is_enable"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
