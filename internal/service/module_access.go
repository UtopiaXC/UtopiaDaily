package service

import (
	"strings"

	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
)

// ResolveAllowedModuleSet resolves whether a role is admin (unrestricted) or
// returns its whitelisted scraper module IDs and lookup set.
func ResolveAllowedModuleSet(roleRepo *repository.RoleRepository, roleID uint, roleName string) (bool, []string, map[string]bool) {
	if strings.EqualFold(strings.TrimSpace(roleName), "admin") {
		return true, nil, nil
	}
	allowedSet := make(map[string]bool)
	if roleRepo == nil || roleID == 0 {
		return false, []string{}, allowedSet
	}
	ids, err := roleRepo.GetAllowedModuleIDs(roleID)
	if err != nil {
		return false, []string{}, allowedSet
	}
	for _, id := range ids {
		if id != "" {
			allowedSet[id] = true
		}
	}
	return false, ids, allowedSet
}
