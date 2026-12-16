package repository

import (
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"gorm.io/gorm"
)

type ProxyRepository struct {
	db *gorm.DB
}

func NewProxyRepository(db *gorm.DB) *ProxyRepository {
	return &ProxyRepository{db: db}
}

func (r *ProxyRepository) List() ([]model.NetworkProxy, error) {
	var list []model.NetworkProxy
	err := r.db.Order("id ASC").Find(&list).Error
	return list, err
}

func (r *ProxyRepository) ListEnabled() ([]model.NetworkProxy, error) {
	var list []model.NetworkProxy
	err := r.db.Where("enabled = ?", true).Order("id ASC").Find(&list).Error
	return list, err
}

func (r *ProxyRepository) GetByID(id uint) (*model.NetworkProxy, error) {
	var p model.NetworkProxy
	if err := r.db.Where("id = ?", id).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProxyRepository) GetByName(name string) (*model.NetworkProxy, error) {
	var p model.NetworkProxy
	if err := r.db.Where("name = ?", name).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProxyRepository) Create(p *model.NetworkProxy) error {
	now := time.Now().UTC()
	p.CreatedAt = now
	p.UpdatedAt = now
	return r.db.Create(p).Error
}

func (r *ProxyRepository) Update(id uint, updates map[string]any) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.Model(&model.NetworkProxy{}).Where("id = ?", id).Updates(updates).Error
}

func (r *ProxyRepository) Delete(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		_ = tx.Model(&model.Module{}).Where("proxy_id = ?", id).Update("proxy_id", nil).Error
		return tx.Where("id = ?", id).Delete(&model.NetworkProxy{}).Error
	})
}
