package model

import "time"

type StoreRepository struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Name         string     `gorm:"size:128;not null" json:"name"`
	URL          string     `gorm:"size:512;not null;uniqueIndex" json:"url"`
	Enabled      bool       `gorm:"default:true;not null" json:"enabled"`
	Priority     int        `gorm:"default:100;not null" json:"priority"`
	LastSyncedAt *time.Time `json:"last_synced_at,omitempty"`
	LastError    string     `gorm:"type:text" json:"last_error,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (StoreRepository) TableName() string {
	return "store_repositories"
}

type StoreInstallation struct {
	ID               uint             `gorm:"primaryKey" json:"id"`
	PackageID        string           `gorm:"size:128;not null;uniqueIndex:idx_store_pkg_kind" json:"package_id"`
	Kind             string           `gorm:"size:32;not null;uniqueIndex:idx_store_pkg_kind" json:"kind"`
	RepositoryID     *uint            `gorm:"index" json:"repository_id,omitempty"`
	Repository       *StoreRepository `gorm:"foreignKey:RepositoryID;references:ID;constraint:OnDelete:SET NULL;" json:"-"`
	InstalledVersion string           `gorm:"size:32;not null" json:"installed_version"`
	SHA256           string           `gorm:"size:64" json:"sha256,omitempty"`
	InstallPath      string           `gorm:"size:255;not null" json:"install_path"`
	InstalledAt      time.Time        `json:"installed_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}

func (StoreInstallation) TableName() string {
	return "store_installations"
}
