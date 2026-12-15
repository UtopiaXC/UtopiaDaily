package repository

import (
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"gorm.io/gorm"
)

type PasskeyRepository struct {
	db *gorm.DB
}

func NewPasskeyRepository(db *gorm.DB) *PasskeyRepository {
	return &PasskeyRepository{db: db}
}

func (r *PasskeyRepository) Create(pk *model.UserPasskey) error {
	return r.db.Create(pk).Error
}

func (r *PasskeyRepository) ListByUserID(userID uint) ([]model.UserPasskey, error) {
	var rows []model.UserPasskey
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&rows).Error
	return rows, err
}

func (r *PasskeyRepository) FindByCredentialID(credID string) (*model.UserPasskey, error) {
	var row model.UserPasskey
	err := r.db.Where("credential_id = ?", credID).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *PasskeyRepository) FindByIDAndUser(id, userID uint) (*model.UserPasskey, error) {
	var row model.UserPasskey
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *PasskeyRepository) CountByUserID(userID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.UserPasskey{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *PasskeyRepository) UpdateCredentialUsage(id uint, credJSON string, signCount uint32, usedAt time.Time) error {
	return r.db.Model(&model.UserPasskey{}).Where("id = ?", id).Updates(map[string]any{
		"credential_json": credJSON,
		"sign_count":      signCount,
		"last_used_at":    &usedAt,
	}).Error
}

func (r *PasskeyRepository) Rename(id, userID uint, name string) error {
	return r.db.Model(&model.UserPasskey{}).Where("id = ? AND user_id = ?", id, userID).
		Update("name", name).Error
}

func (r *PasskeyRepository) Delete(id, userID uint) (int64, error) {
	res := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.UserPasskey{})
	return res.RowsAffected, res.Error
}
