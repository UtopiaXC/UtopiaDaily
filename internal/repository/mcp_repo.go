package repository

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"gorm.io/gorm"
)

type MCPRepository struct {
	db *gorm.DB
}

func NewMCPRepository(db *gorm.DB) *MCPRepository {
	return &MCPRepository{db: db}
}

func HashMCPToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func generateRawMCPToken() (string, string, string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", "", "", err
	}
	raw := "ud_mcp_" + hex.EncodeToString(buf)
	prefix := raw
	if len(prefix) > 15 {
		prefix = prefix[:15]
	}
	return raw, HashMCPToken(raw), prefix, nil
}

func (r *MCPRepository) ListTokens() ([]model.MCPToken, error) {
	var tokens []model.MCPToken
	err := r.db.Order("created_at DESC, id DESC").Find(&tokens).Error
	return tokens, err
}

func (r *MCPRepository) ListTokensByUser(userID uint) ([]model.MCPToken, error) {
	var tokens []model.MCPToken
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC, id DESC").Find(&tokens).Error
	return tokens, err
}

func (r *MCPRepository) CreateToken(userID uint, name string) (*model.MCPToken, string, error) {
	raw, hash, prefix, err := generateRawMCPToken()
	if err != nil {
		return nil, "", fmt.Errorf("generate token: %w", err)
	}
	rec := &model.MCPToken{
		UserID:      userID,
		Name:        name,
		TokenHash:   hash,
		TokenPrefix: prefix,
		RawToken:    raw,
		IsEnabled:   true,
	}
	if err := r.db.Create(rec).Error; err != nil {
		return nil, "", err
	}
	return rec, raw, nil
}

func (r *MCPRepository) GetByID(id uint) (*model.MCPToken, error) {
	var tok model.MCPToken
	if err := r.db.Where("id = ?", id).First(&tok).Error; err != nil {
		return nil, err
	}
	return &tok, nil
}

func (r *MCPRepository) RenameToken(id uint, name string) error {
	return r.db.Model(&model.MCPToken{}).Where("id = ?", id).Updates(map[string]any{
		"name":       name,
		"updated_at": time.Now().UTC(),
	}).Error
}

func (r *MCPRepository) SetTokenEnabled(id uint, enabled bool) error {
	return r.db.Model(&model.MCPToken{}).Where("id = ?", id).Update("is_enabled", enabled).Error
}

func (r *MCPRepository) DeleteToken(id uint) error {
	return r.db.Delete(&model.MCPToken{}, id).Error
}

func (r *MCPRepository) AuthenticateToken(raw string) (*model.MCPToken, error) {
	hash := HashMCPToken(raw)
	var tok model.MCPToken
	if err := r.db.Where("token_hash = ? AND is_enabled = ?", hash, true).First(&tok).Error; err != nil {
		return nil, err
	}
	now := time.Now()
	_ = r.db.Model(&model.MCPToken{}).Where("id = ?", tok.ID).Update("last_used_at", &now).Error
	tok.LastUsedAt = &now
	return &tok, nil
}
