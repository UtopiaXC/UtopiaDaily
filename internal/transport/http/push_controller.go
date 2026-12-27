package http

import (
	"net/http"
	"strconv"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/security"
	"github.com/UtopiaXC/UtopiaDaily/internal/service"
	"github.com/gin-gonic/gin"
)

type PushController struct {
	pushSvc    *service.PushService
	scraperSvc *service.ScraperService
	themeSvc   *service.ThemeService
	proxySvc   *service.ProxyService
}

func NewPushController(pushSvc *service.PushService, scraperSvc *service.ScraperService, themeSvc *service.ThemeService) *PushController {
	return &PushController{
		pushSvc:    pushSvc,
		scraperSvc: scraperSvc,
		themeSvc:   themeSvc,
	}
}

func (ctl *PushController) AttachProxyService(proxySvc *service.ProxyService) {
	ctl.proxySvc = proxySvc
}

func (ctl *PushController) ListProxyOptions(c *gin.Context) {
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

func (ctl *PushController) SetModuleProxy(c *gin.Context) {
	var req struct {
		ProxyID *uint `json:"proxy_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.pushSvc.SetModuleProxy(c.Param("id"), req.ProxyID); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *PushController) SetModuleTimeout(c *gin.Context) {
	var req struct {
		TimeoutSeconds *int `json:"timeout_seconds"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.pushSvc.SetModuleTimeout(c.Param("id"), req.TimeoutSeconds); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *PushController) ListModules(c *gin.Context) {
	list, err := ctl.pushSvc.ListModules()
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, list)
}

func (ctl *PushController) Detail(c *gin.Context) {
	detail, err := ctl.pushSvc.GetModuleDetail(c.Param("id"))
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, detail)
}

func (ctl *PushController) Enable(c *gin.Context) {
	if err := ctl.pushSvc.EnableModule(c.Request.Context(), c.Param("id")); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *PushController) Disable(c *gin.Context) {
	if err := ctl.pushSvc.DisableModule(c.Param("id")); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *PushController) Reload(c *gin.Context) {
	if err := ctl.pushSvc.ReloadAll(); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *PushController) PrepareEnv(c *gin.Context) {
	out, err := ctl.pushSvc.PrepareEnv(c.Request.Context(), c.Param("id"))
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok", "output": out})
}

func (ctl *PushController) SaveConfig(c *gin.Context) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.pushSvc.SaveConfig(c.Param("id"), payload); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *PushController) ExecuteAction(c *gin.Context) {
	var req service.ModuleActionRequest
	_ = c.ShouldBindJSON(&req)
	res, err := ctl.pushSvc.ExecuteAction(c.Request.Context(), c.Param("id"), c.Param("action"), req)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}

func (ctl *PushController) TestConfig(c *gin.Context) {
	var payload map[string]any
	_ = c.ShouldBindJSON(&payload)
	res, err := ctl.pushSvc.TestConfig(c.Request.Context(), c.Param("id"), payload)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}

func (ctl *PushController) ListLogs(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "30"))
	logs, err := ctl.pushSvc.ListDeliveryLogs(limit)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, logs)
}

func (ctl *PushController) ListUserSubscriptions(c *gin.Context) {
	user, ok := security.CurrentUser(c)
	if !ok {
		common.RespondError(c, http.StatusUnauthorized, common.ErrAuthUnauthorized)
		return
	}
	subs, err := ctl.pushSvc.ListUserSubscriptions(user.ID)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	pushMods, _ := ctl.pushSvc.ListPushModuleOptions()
	scraperMods, _ := ctl.scraperSvc.ListModules()
	scraperMods = ctl.pushSvc.FilterAllowedScraperModules(user.ID, scraperMods)
	recentLogs, _ := ctl.pushSvc.ListUserDeliveryLogs(user.ID, 20)
	var pushThemes []service.ThemeSummaryView
	if ctl.themeSvc != nil {
		pushThemes, _ = ctl.themeSvc.ListThemes(model.ThemeKindPush, true)
	}
	common.RespondSuccess(c, gin.H{
		"subscriptions":         subs,
		"push_modules":          pushMods,
		"scraper_modules":       scraperMods,
		"push_themes":           pushThemes,
		"source_classification": ctl.pushSvc.ListUserSourceClassificationMetaForUser(user.ID),
		"quotas":                ctl.pushSvc.GetUserPushQuotas(),
		"recent_logs":           recentLogs,
	})
}

func (ctl *PushController) UpsertUserSubscription(c *gin.Context) {
	user, ok := security.CurrentUser(c)
	if !ok {
		common.RespondError(c, http.StatusUnauthorized, common.ErrAuthUnauthorized)
		return
	}
	var req service.UserPushSubscriptionDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	res, err := ctl.pushSvc.UpsertUserSubscription(user.ID, req)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}

func (ctl *PushController) UpdateUserSubscription(c *gin.Context) {
	user, ok := security.CurrentUser(c)
	if !ok {
		common.RespondError(c, http.StatusUnauthorized, common.ErrAuthUnauthorized)
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	var req service.UserPushSubscriptionDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	res, err := ctl.pushSvc.UpdateUserSubscription(user.ID, uint(id), req)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}

func (ctl *PushController) DeleteUserSubscription(c *gin.Context) {
	user, ok := security.CurrentUser(c)
	if !ok {
		common.RespondError(c, http.StatusUnauthorized, common.ErrAuthUnauthorized)
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.pushSvc.DeleteUserSubscription(user.ID, uint(id)); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *PushController) RunUserSubscription(c *gin.Context) {
	user, ok := security.CurrentUser(c)
	if !ok {
		common.RespondError(c, http.StatusUnauthorized, common.ErrAuthUnauthorized)
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.pushSvc.RunUserSubscriptionByUser(c.Request.Context(), user, uint(id)); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *PushController) TestUserPush(c *gin.Context) {
	user, ok := security.CurrentUser(c)
	if !ok {
		common.RespondError(c, http.StatusUnauthorized, common.ErrAuthUnauthorized)
		return
	}
	var req service.UserPushSubscriptionDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if _, err := ctl.pushSvc.TestUserSubscription(c.Request.Context(), user, req); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}
