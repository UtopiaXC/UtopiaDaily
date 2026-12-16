package http

import (
	"net/http"
	"strconv"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/service"
	"github.com/gin-gonic/gin"
)

type ConfigController struct {
	cfgSvc   *service.ConfigService
	proxySvc *service.ProxyService
}

func NewConfigController(cfgSvc *service.ConfigService) *ConfigController {
	return &ConfigController{cfgSvc: cfgSvc}
}

func (ctl *ConfigController) AttachProxyService(proxySvc *service.ProxyService) {
	ctl.proxySvc = proxySvc
}

func (ctl *ConfigController) ListSystemConfigs(c *gin.Context) {
	allowed := map[string]bool{
		"system":         true,
		"security":       true,
		"smtp":           true,
		"classification": true,
	}
	items, err := ctl.cfgSvc.ListSystemConfigs(allowed)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, items)
}

func (ctl *ConfigController) UpdateSystemConfigsBatch(c *gin.Context) {
	var req struct {
		Configs map[string]any `json:"configs"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Configs == nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.cfgSvc.UpdateBatchConfigs(req.Configs, false); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ConfigController) UpdateSystemConfig(c *gin.Context) {
	key := c.Param("key")
	var req struct {
		Value string `json:"value"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.cfgSvc.UpdateConfig(key, req.Value, false); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ConfigController) TestSMTP(c *gin.Context) {
	var req service.SMTPTestInput
	_ = c.ShouldBindJSON(&req)
	if err := ctl.cfgSvc.TestSMTP(req); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ConfigController) ClassificationSlot(c *gin.Context) {
	common.RespondSuccess(c, ctl.cfgSvc.GetClassificationSlot())
}

func (ctl *ConfigController) ListFrontendConfigs(c *gin.Context) {
	items, err := ctl.cfgSvc.ListSystemConfigs(map[string]bool{"frontend": true})
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, items)
}

func (ctl *ConfigController) UpdateFrontendConfigsBatch(c *gin.Context) {
	var req struct {
		Configs map[string]any `json:"configs"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Configs == nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.cfgSvc.UpdateBatchConfigs(req.Configs, true); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ConfigController) UpdateFrontendConfig(c *gin.Context) {
	key := c.Param("key")
	var req struct {
		Value string `json:"value"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.cfgSvc.UpdateConfig(key, req.Value, true); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ConfigController) ListProxies(c *gin.Context) {
	if ctl.proxySvc == nil {
		common.RespondSuccess(c, []any{})
		return
	}
	list, err := ctl.proxySvc.List()
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, list)
}

func (ctl *ConfigController) CreateProxy(c *gin.Context) {
	if ctl.proxySvc == nil {
		common.RespondError(c, http.StatusServiceUnavailable, common.ErrOperationFailed)
		return
	}
	var req service.ProxyInput
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	res, err := ctl.proxySvc.Create(req)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}

func (ctl *ConfigController) UpdateProxy(c *gin.Context) {
	if ctl.proxySvc == nil {
		common.RespondError(c, http.StatusServiceUnavailable, common.ErrOperationFailed)
		return
	}
	id64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id64 == 0 {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	var req service.ProxyInput
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	res, err := ctl.proxySvc.Update(uint(id64), req)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}

func (ctl *ConfigController) DeleteProxy(c *gin.Context) {
	if ctl.proxySvc == nil {
		common.RespondError(c, http.StatusServiceUnavailable, common.ErrOperationFailed)
		return
	}
	id64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id64 == 0 {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.proxySvc.Delete(uint(id64)); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ConfigController) TestProxy(c *gin.Context) {
	if ctl.proxySvc == nil {
		common.RespondError(c, http.StatusServiceUnavailable, common.ErrOperationFailed)
		return
	}
	var req service.ProxyTestInput
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	res, err := ctl.proxySvc.Test(c.Request.Context(), req)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}
