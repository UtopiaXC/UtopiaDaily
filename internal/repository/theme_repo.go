package repository

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/theme"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ThemeRepository struct {
	db *gorm.DB
}

func NewThemeRepository(db *gorm.DB) *ThemeRepository {
	return &ThemeRepository{db: db}
}

func (r *ThemeRepository) SyncTheme(desc theme.Descriptor) error {
	now := time.Now().UTC()
	return r.db.Transaction(func(tx *gorm.DB) error {
		var existing model.Theme
		err := tx.Where("id = ?", desc.ID).First(&existing).Error
		if err != nil {
			var defaultCnt int64
			_ = tx.Model(&model.Theme{}).Where("kind = ? AND is_default = ?", desc.Kind, true).Count(&defaultCnt).Error
			isDef := defaultCnt == 0 && (desc.ID == "classic" || desc.ID == "push_classic")
			rec := model.Theme{
				ID:             desc.ID,
				Kind:           desc.Kind,
				Source:         desc.Source,
				NameKey:        desc.NameKey,
				DescriptionKey: desc.DescriptionKey,
				Version:        desc.Version,
				Author:         desc.Author,
				PreviewPath:    desc.PreviewPath,
				Enabled:        true,
				IsDefault:      isDef,
				CreatedAt:      now,
				UpdatedAt:      now,
			}
			if err := tx.Create(&rec).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Model(&model.Theme{}).Where("id = ?", desc.ID).Updates(map[string]any{
				"kind":            desc.Kind,
				"source":          desc.Source,
				"name_key":        desc.NameKey,
				"description_key": desc.DescriptionKey,
				"version":         desc.Version,
				"author":          desc.Author,
				"preview_path":    desc.PreviewPath,
				"updated_at":      now,
			}).Error; err != nil {
				return err
			}
		}

		for _, field := range desc.Configs {
			var cfgRow model.ThemeConfig
			if err := tx.Where("theme_id = ? AND config_key = ?", desc.ID, field.Key).First(&cfgRow).Error; err != nil {
				_ = tx.Create(&model.ThemeConfig{
					ThemeID:     desc.ID,
					ConfigKey:   field.Key,
					ScalarValue: field.DefaultValue,
					UpdatedAt:   now,
				}).Error
			}
		}

		if err := tx.Where("theme_id = ?", desc.ID).Delete(&model.ThemeChannelCompatibility{}).Error; err != nil {
			return err
		}
		for _, ch := range desc.CompatibleChannels {
			trimmed := strings.TrimSpace(ch)
			if trimmed == "" {
				continue
			}
			_ = tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.ThemeChannelCompatibility{
				ThemeID:      desc.ID,
				PushModuleID: trimmed,
			}).Error
		}
		return nil
	})
}

func (r *ThemeRepository) RemoveMissingExternalThemes(activeExternalIDs map[string]bool) error {
	var externals []model.Theme
	if err := r.db.Where("source = ?", model.ThemeSourceExternal).Find(&externals).Error; err != nil {
		return err
	}
	for _, t := range externals {
		if !activeExternalIDs[t.ID] {
			_ = r.db.Where("id = ?", t.ID).Delete(&model.Theme{}).Error
		}
	}
	return nil
}

func (r *ThemeRepository) RemoveMissingBuiltinThemes(activeBuiltinIDs map[string]bool) error {
	var builtins []model.Theme
	if err := r.db.Where("source = ?", model.ThemeSourceBuiltin).Find(&builtins).Error; err != nil {
		return err
	}
	for _, t := range builtins {
		if !activeBuiltinIDs[t.ID] {
			_ = r.db.Where("id = ?", t.ID).Delete(&model.Theme{}).Error
		}
	}
	return nil
}

func (r *ThemeRepository) ListByKind(kind string, onlyEnabled bool) ([]model.Theme, error) {
	var list []model.Theme
	q := r.db.Model(&model.Theme{})
	if kind != "" {
		q = q.Where("kind = ?", kind)
	}
	if onlyEnabled {
		q = q.Where("enabled = ?", true)
	}
	err := q.Order("is_default DESC, source ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *ThemeRepository) GetByID(id string) (*model.Theme, error) {
	var t model.Theme
	if err := r.db.Where("id = ?", id).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *ThemeRepository) GetDefault(kind string) (*model.Theme, error) {
	var t model.Theme
	if err := r.db.Where("kind = ? AND is_default = ?", kind, true).First(&t).Error; err == nil {
		return &t, nil
	}
	if err := r.db.Where("kind = ? AND enabled = ?", kind, true).Order("id ASC").First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *ThemeRepository) SetEnabled(id string, enabled bool) error {
	return r.db.Model(&model.Theme{}).Where("id = ?", id).Updates(map[string]any{
		"enabled":    enabled,
		"updated_at": time.Now().UTC(),
	}).Error
}

func (r *ThemeRepository) SetDefault(kind, id string) error {
	now := time.Now().UTC()
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Theme{}).Where("kind = ?", kind).Updates(map[string]any{
			"is_default": false,
			"updated_at": now,
		}).Error; err != nil {
			return err
		}
		return tx.Model(&model.Theme{}).Where("id = ? AND kind = ?", id, kind).Updates(map[string]any{
			"is_default": true,
			"enabled":    true,
			"updated_at": now,
		}).Error
	})
}

func (r *ThemeRepository) GetConfigMap(themeID string) (map[string]string, error) {
	var rows []model.ThemeConfig
	if err := r.db.Where("theme_id = ?", themeID).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, row := range rows {
		out[row.ConfigKey] = row.ScalarValue
	}
	return out, nil
}

func (r *ThemeRepository) SaveConfigValues(themeID string, values map[string]any) error {
	now := time.Now().UTC()
	return r.db.Transaction(func(tx *gorm.DB) error {
		for key, raw := range values {
			strVal := ""
			switch v := raw.(type) {
			case string:
				strVal = v
			case bool:
				if v {
					strVal = "true"
				} else {
					strVal = "false"
				}
			case float64:
				if v == float64(int64(v)) {
					strVal = strconv.FormatInt(int64(v), 10)
				} else {
					strVal = strconv.FormatFloat(v, 'f', -1, 64)
				}
			default:
				if raw != nil {
					strVal = fmt.Sprintf("%v", raw)
				}
			}
			var existing model.ThemeConfig
			err := tx.Where("theme_id = ? AND config_key = ?", themeID, key).First(&existing).Error
			if err != nil {
				if err := tx.Create(&model.ThemeConfig{
					ThemeID:     themeID,
					ConfigKey:   key,
					ScalarValue: strVal,
					UpdatedAt:   now,
				}).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Model(&existing).Updates(map[string]any{
					"scalar_value": strVal,
					"updated_at":   now,
				}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *ThemeRepository) ListCompatibleChannels(themeID string) ([]string, error) {
	var rows []model.ThemeChannelCompatibility
	if err := r.db.Where("theme_id = ?", themeID).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.PushModuleID)
	}
	return out, nil
}
