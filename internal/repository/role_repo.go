package repository

import (
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"gorm.io/gorm"
)

type RoleWithCount struct {
	ID              uint     `json:"id"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	IsSystem        bool     `json:"is_system"`
	MCPRateLimitRPM int      `json:"mcp_rate_limit_rpm"`
	MCPMaxResults   int      `json:"mcp_max_results"`
	UserCount       int64    `json:"user_count"`
	Permissions     []string `json:"permissions"`
	AllowedModules  []string `json:"allowed_modules"`
}

type RoleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

func (r *RoleRepository) ListPermissions() ([]model.Permission, error) {
	var perms []model.Permission
	err := r.db.Order("group_code ASC, code ASC").Find(&perms).Error
	return perms, err
}

func (r *RoleRepository) ListRolesWithCounts() ([]RoleWithCount, error) {
	var roles []model.Role
	if err := r.db.Preload("Permissions").Order("id ASC").Find(&roles).Error; err != nil {
		return nil, err
	}

	type countRow struct {
		RoleID uint
		Total  int64
	}
	var counts []countRow
	if err := r.db.Model(&model.User{}).Select("role_id, COUNT(*) AS total").Group("role_id").Scan(&counts).Error; err != nil {
		return nil, err
	}
	countMap := make(map[uint]int64, len(counts))
	for _, c := range counts {
		countMap[c.RoleID] = c.Total
	}

	var accessRows []model.RoleModuleAccess
	_ = r.db.Find(&accessRows).Error
	accessMap := make(map[uint][]string)
	for _, row := range accessRows {
		accessMap[row.RoleID] = append(accessMap[row.RoleID], row.ModuleID)
	}

	result := make([]RoleWithCount, 0, len(roles))
	for _, role := range roles {
		codes := make([]string, 0, len(role.Permissions))
		for _, p := range role.Permissions {
			codes = append(codes, p.Code)
		}
		mods := accessMap[role.ID]
		if mods == nil {
			mods = []string{}
		}
		result = append(result, RoleWithCount{
			ID:              role.ID,
			Name:            role.Name,
			Description:     role.Description,
			IsSystem:        role.IsSystem,
			MCPRateLimitRPM: role.MCPRateLimitRPM,
			MCPMaxResults:   role.MCPMaxResults,
			UserCount:       countMap[role.ID],
			Permissions:     codes,
			AllowedModules:  mods,
		})
	}
	return result, nil
}

func (r *RoleRepository) FindByID(id uint) (*model.Role, error) {
	var role model.Role
	err := r.db.Preload("Permissions").Where("id = ?", id).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *RoleRepository) FindByName(name string) (*model.Role, error) {
	var role model.Role
	err := r.db.Preload("Permissions").Where("name = ?", name).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *RoleRepository) CountUsersInRole(roleID uint) (int64, error) {
	var cnt int64
	err := r.db.Model(&model.User{}).Where("role_id = ?", roleID).Count(&cnt).Error
	return cnt, err
}

func (r *RoleRepository) FindPermissionsByCodes(codes []string) ([]model.Permission, error) {
	if len(codes) == 0 {
		return nil, nil
	}
	var perms []model.Permission
	err := r.db.Where("code IN ?", codes).Find(&perms).Error
	return perms, err
}

func (r *RoleRepository) CreateRole(name, description string, mcpRateLimitRPM, mcpMaxResults int, perms []model.Permission) (*model.Role, error) {
	now := time.Now().UTC()
	if mcpRateLimitRPM < 0 {
		mcpRateLimitRPM = 0
	}
	if mcpMaxResults <= 0 {
		mcpMaxResults = 50
	}
	role := &model.Role{
		Name:            name,
		Description:     description,
		IsSystem:        false,
		MCPRateLimitRPM: mcpRateLimitRPM,
		MCPMaxResults:   mcpMaxResults,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(role).Error; err != nil {
			return err
		}
		if len(perms) > 0 {
			if err := tx.Model(role).Association("Permissions").Replace(perms); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return role, nil
}

func (r *RoleRepository) UpdateRole(roleID uint, name, description string, mcpRateLimitRPM, mcpMaxResults int, perms []model.Permission) error {
	if mcpRateLimitRPM < 0 {
		mcpRateLimitRPM = 0
	}
	if mcpMaxResults <= 0 {
		mcpMaxResults = 50
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		var role model.Role
		if err := tx.Where("id = ?", roleID).First(&role).Error; err != nil {
			return err
		}
		if err := tx.Model(&role).Updates(map[string]any{
			"name":               name,
			"description":        description,
			"mcp_rate_limit_rpm": mcpRateLimitRPM,
			"mcp_max_results":    mcpMaxResults,
			"updated_at":         time.Now().UTC(),
		}).Error; err != nil {
			return err
		}
		return tx.Model(&role).Association("Permissions").Replace(perms)
	})
}

func (r *RoleRepository) DeleteRole(roleID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&model.RolePermission{}).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id = ?", roleID).Delete(&model.RoleModuleAccess{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Role{}, roleID).Error
	})
}

func (r *RoleRepository) GetAllowedModuleIDs(roleID uint) ([]string, error) {
	if roleID == 0 {
		return []string{}, nil
	}
	var ids []string
	err := r.db.Model(&model.RoleModuleAccess{}).Where("role_id = ?", roleID).Pluck("module_id", &ids).Error
	if ids == nil {
		ids = []string{}
	}
	return ids, err
}

func (r *RoleRepository) SetAllowedModuleIDs(roleID uint, moduleIDs []string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&model.RoleModuleAccess{}).Error; err != nil {
			return err
		}
		seen := make(map[string]bool, len(moduleIDs))
		for _, mid := range moduleIDs {
			if mid == "" || seen[mid] {
				continue
			}
			seen[mid] = true
			if err := tx.Create(&model.RoleModuleAccess{RoleID: roleID, ModuleID: mid}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *RoleRepository) GetAllowedRoleIDsForModule(moduleID string) ([]uint, error) {
	var ids []uint
	err := r.db.Model(&model.RoleModuleAccess{}).Where("module_id = ?", moduleID).Pluck("role_id", &ids).Error
	if ids == nil {
		ids = []uint{}
	}
	return ids, err
}

func (r *RoleRepository) SetAllowedRoleIDsForModule(moduleID string, roleIDs []uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("module_id = ?", moduleID).Delete(&model.RoleModuleAccess{}).Error; err != nil {
			return err
		}
		seen := make(map[uint]bool, len(roleIDs))
		for _, rid := range roleIDs {
			if rid == 0 || seen[rid] {
				continue
			}
			seen[rid] = true
			if err := tx.Create(&model.RoleModuleAccess{RoleID: rid, ModuleID: moduleID}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
