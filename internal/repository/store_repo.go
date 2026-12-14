package repository

import (
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"gorm.io/gorm"
)

type StoreRepository struct {
	db *gorm.DB
}

func NewStoreRepository(db *gorm.DB) *StoreRepository {
	return &StoreRepository{db: db}
}

func (r *StoreRepository) ListRepositories(onlyEnabled bool) ([]model.StoreRepository, error) {
	var list []model.StoreRepository
	q := r.db.Model(&model.StoreRepository{})
	if onlyEnabled {
		q = q.Where("enabled = ?", true)
	}
	err := q.Order("priority ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *StoreRepository) GetRepository(id uint) (*model.StoreRepository, error) {
	var rec model.StoreRepository
	if err := r.db.Where("id = ?", id).First(&rec).Error; err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *StoreRepository) CreateRepository(rec *model.StoreRepository) error {
	now := time.Now().UTC()
	rec.CreatedAt = now
	rec.UpdatedAt = now
	return r.db.Create(rec).Error
}

func (r *StoreRepository) UpdateRepository(rec *model.StoreRepository) error {
	rec.UpdatedAt = time.Now().UTC()
	return r.db.Model(&model.StoreRepository{}).Where("id = ?", rec.ID).Updates(map[string]any{
		"name":       rec.Name,
		"url":        rec.URL,
		"enabled":    rec.Enabled,
		"priority":   rec.Priority,
		"updated_at": rec.UpdatedAt,
	}).Error
}

func (r *StoreRepository) RecordSyncResult(id uint, syncErr string) error {
	now := time.Now().UTC()
	return r.db.Model(&model.StoreRepository{}).Where("id = ?", id).Updates(map[string]any{
		"last_synced_at": now,
		"last_error":     syncErr,
		"updated_at":     now,
	}).Error
}

func (r *StoreRepository) DeleteRepository(id uint) error {
	return r.db.Where("id = ?", id).Delete(&model.StoreRepository{}).Error
}

func (r *StoreRepository) ListInstallations(kind string) ([]model.StoreInstallation, error) {
	var list []model.StoreInstallation
	q := r.db.Model(&model.StoreInstallation{})
	if kind != "" {
		q = q.Where("kind = ?", kind)
	}
	err := q.Order("installed_at DESC, id DESC").Find(&list).Error
	return list, err
}

func (r *StoreRepository) GetInstallation(packageID, kind string) (*model.StoreInstallation, error) {
	var rec model.StoreInstallation
	if err := r.db.Where("package_id = ? AND kind = ?", packageID, kind).First(&rec).Error; err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *StoreRepository) SaveInstallation(rec *model.StoreInstallation) error {
	now := time.Now().UTC()
	var existing model.StoreInstallation
	err := r.db.Where("package_id = ? AND kind = ?", rec.PackageID, rec.Kind).First(&existing).Error
	if err != nil {
		rec.InstalledAt = now
		rec.UpdatedAt = now
		return r.db.Create(rec).Error
	}
	return r.db.Model(&existing).Updates(map[string]any{
		"repository_id":     rec.RepositoryID,
		"installed_version": rec.InstalledVersion,
		"sha256":            rec.SHA256,
		"install_path":      rec.InstallPath,
		"updated_at":        now,
	}).Error
}

func (r *StoreRepository) DeleteInstallation(packageID, kind string) error {
	return r.db.Where("package_id = ? AND kind = ?", packageID, kind).Delete(&model.StoreInstallation{}).Error
}
