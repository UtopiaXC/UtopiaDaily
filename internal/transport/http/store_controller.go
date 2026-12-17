package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/service"
	"github.com/gin-gonic/gin"
)

type StoreController struct {
	storeSvc *service.StoreService
}

func NewStoreController(storeSvc *service.StoreService) *StoreController {
	return &StoreController{storeSvc: storeSvc}
}

func (ctl *StoreController) ListRepositories(c *gin.Context) {
	list, err := ctl.storeSvc.ListRepositories()
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, list)
}

func (ctl *StoreController) CreateRepository(c *gin.Context) {
	var req service.StoreRepoInput
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	rec, err := ctl.storeSvc.CreateRepository(req)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, rec)
}

func (ctl *StoreController) UpdateRepository(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	var req service.StoreRepoInput
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	rec, err := ctl.storeSvc.UpdateRepository(uint(id), req)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, rec)
}

func (ctl *StoreController) DeleteRepository(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.storeSvc.DeleteRepository(uint(id)); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *StoreController) RefreshRepository(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	idx, err := ctl.storeSvc.RefreshRepository(c.Request.Context(), uint(id))
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, idx)
}

func parseStoreKindsParam(rawKind string) []string {
	var kinds []string
	if strings.TrimSpace(rawKind) != "" {
		for _, k := range strings.Split(rawKind, ",") {
			if trimmed := strings.TrimSpace(k); trimmed != "" {
				kinds = append(kinds, trimmed)
			}
		}
	}
	return kinds
}

func (ctl *StoreController) ListCatalog(c *gin.Context) {
	kinds := parseStoreKindsParam(c.Query("kind"))
	forceRefresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	res, err := ctl.storeSvc.ListCatalogWithOptions(c.Request.Context(), kinds, forceRefresh)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}

func (ctl *StoreController) CheckUpdates(c *gin.Context) {
	kinds := parseStoreKindsParam(c.Query("kind"))
	forceRefresh := c.Query("refresh") == "1" || strings.EqualFold(c.Query("refresh"), "true")
	res, err := ctl.storeSvc.CheckUpdates(c.Request.Context(), kinds, forceRefresh)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}

func (ctl *StoreController) ListInstallations(c *gin.Context) {
	list, err := ctl.storeSvc.ListInstallations(strings.TrimSpace(c.Query("kind")))
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, list)
}

func (ctl *StoreController) Install(c *gin.Context) {
	var req service.StoreInstallInput
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	inst, err := ctl.storeSvc.InstallPackage(c.Request.Context(), req)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, inst)
}

func (ctl *StoreController) Uninstall(c *gin.Context) {
	var req struct {
		PackageID string `json:"package_id"`
		Kind      string `json:"kind"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.storeSvc.UninstallPackage(req.PackageID, req.Kind); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}
