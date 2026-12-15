package http

import (
	"net/http"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/database"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/UtopiaXC/UtopiaDaily/internal/security"
	"github.com/UtopiaXC/UtopiaDaily/internal/service"
	"github.com/gin-gonic/gin"
)

type NewspaperController struct {
	newsSvc  *service.NewspaperService
	cfgSvc   *service.ConfigService
	roleRepo *repository.RoleRepository
}

func NewNewspaperController(newsSvc *service.NewspaperService, cfgSvc *service.ConfigService) *NewspaperController {
	return &NewspaperController{newsSvc: newsSvc, cfgSvc: cfgSvc}
}

func (ctl *NewspaperController) AttachRoleRepository(roleRepo *repository.RoleRepository) {
	ctl.roleRepo = roleRepo
}

func (ctl *NewspaperController) Latest(c *gin.Context) {
	var roleID uint
	var roleName string

	if user, ok := security.CurrentUser(c); ok && user != nil && user.Status == model.UserStatusActive {
		if !security.HasPermission(c, database.PermNewspaperView) {
			common.RespondError(c, http.StatusForbidden, common.ErrNewspaperForbidden)
			return
		}
		roleID = user.RoleID
		if user.Role != nil {
			roleName = user.Role.Name
		}
	} else {
		if ctl.cfgSvc != nil && ctl.cfgSvc.GetNewspaperVisibility() != "public" {
			common.RespondError(c, http.StatusUnauthorized, common.ErrAuthUnauthorized)
			return
		}
		if ctl.roleRepo != nil {
			guestRole, err := ctl.roleRepo.FindByName("guest")
			if err != nil || guestRole == nil {
				common.RespondError(c, http.StatusForbidden, common.ErrNewspaperForbidden)
				return
			}
			hasPerm := false
			for _, p := range guestRole.Permissions {
				if p.Code == database.PermNewspaperView {
					hasPerm = true
					break
				}
			}
			if !hasPerm {
				common.RespondError(c, http.StatusForbidden, common.ErrNewspaperForbidden)
				return
			}
			roleID = guestRole.ID
			roleName = guestRole.Name
		}
	}

	source := c.Query("source")
	resp, err := ctl.newsSvc.GetLatestForRole(source, roleID, roleName)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, resp)
}

func (ctl *NewspaperController) ListModuleConfigs(c *gin.Context) {
	items, err := ctl.newsSvc.ListModuleConfigs()
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{
		"modules":               items,
		"source_classification": ctl.newsSvc.ListSourceClassificationMeta(),
	})
}

func (ctl *NewspaperController) SaveModuleConfigs(c *gin.Context) {
	var req struct {
		Modules []repository.NewspaperModuleConfigInput `json:"modules"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.newsSvc.SaveModuleConfigs(req.Modules); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}
