package http

import (
	"net/http"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/service"
	"github.com/gin-gonic/gin"
)

type ScraperController struct {
	scraperSvc *service.ScraperService
	proxySvc   *service.ProxyService
}

func NewScraperController(scraperSvc *service.ScraperService) *ScraperController {
	return &ScraperController{scraperSvc: scraperSvc}
}

func (ctl *ScraperController) AttachProxyService(proxySvc *service.ProxyService) {
	ctl.proxySvc = proxySvc
}

func (ctl *ScraperController) List(c *gin.Context) {
	list, err := ctl.scraperSvc.ListModules()
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, list)
}

func (ctl *ScraperController) Detail(c *gin.Context) {
	detail, err := ctl.scraperSvc.GetModuleDetail(c.Param("id"))
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, detail)
}

func (ctl *ScraperController) Reload(c *gin.Context) {
	if err := ctl.scraperSvc.ReloadAll(); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ScraperController) Enable(c *gin.Context) {
	if err := ctl.scraperSvc.EnableModule(c.Request.Context(), c.Param("id")); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ScraperController) Disable(c *gin.Context) {
	if err := ctl.scraperSvc.DisableModule(c.Param("id")); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ScraperController) PrepareEnv(c *gin.Context) {
	out, err := ctl.scraperSvc.PrepareEnv(c.Request.Context(), c.Param("id"))
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok", "output": out})
}

func (ctl *ScraperController) SaveConfig(c *gin.Context) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.scraperSvc.SaveConfig(c.Param("id"), payload); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ScraperController) TestConfig(c *gin.Context) {
	var payload map[string]any
	_ = c.ShouldBindJSON(&payload)
	res, err := ctl.scraperSvc.TestConfig(c.Request.Context(), c.Param("id"), payload)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}

func (ctl *ScraperController) RunTask(c *gin.Context) {
	res, err := ctl.scraperSvc.RunTaskDetailed(c.Request.Context(), c.Param("id"), c.Param("task"))
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok", "fetched": res.Fetched, "inserted": res.Inserted})
}

func (ctl *ScraperController) ExecuteAction(c *gin.Context) {
	var req service.ModuleActionRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctl.scraperSvc.ExecuteAction(c.Request.Context(), c.Param("id"), c.Param("action"), req)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}

func (ctl *ScraperController) GetModuleAccess(c *gin.Context) {
	items, err := ctl.scraperSvc.GetModuleRoleAccess(c.Param("id"))
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, items)
}

func (ctl *ScraperController) SaveModuleAccess(c *gin.Context) {
	var req struct {
		RoleIDs []uint `json:"role_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.scraperSvc.SaveModuleRoleAccess(c.Param("id"), req.RoleIDs); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ScraperController) ListProxyOptions(c *gin.Context) {
	if ctl.proxySvc == nil {
		common.RespondSuccess(c, []any{})
		return
	}
	list, err := ctl.proxySvc.ListOptions()
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, list)
}

func (ctl *ScraperController) SetModuleProxy(c *gin.Context) {
	var req struct {
		ProxyID *uint `json:"proxy_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.scraperSvc.SetModuleProxy(c.Param("id"), req.ProxyID); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ScraperController) SetModuleTimeout(c *gin.Context) {
	var req struct {
		TimeoutSeconds *int `json:"timeout_seconds"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.scraperSvc.SetModuleTimeout(c.Param("id"), req.TimeoutSeconds); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ScraperController) ServePluginUIAsset(c *gin.Context) {
	data, ctype, err := ctl.scraperSvc.ResolvePluginUIAsset(c.Param("kind"), c.Param("id"), c.Param("filepath"))
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, ctype, data)
}
