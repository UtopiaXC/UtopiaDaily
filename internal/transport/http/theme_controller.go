package http

import (
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/database"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/security"
	"github.com/UtopiaXC/UtopiaDaily/internal/service"
	"github.com/gin-gonic/gin"
)

type ThemeController struct {
	themeSvc *service.ThemeService
	cfgSvc   *service.ConfigService
}

func NewThemeController(themeSvc *service.ThemeService, cfgSvc *service.ConfigService) *ThemeController {
	return &ThemeController{
		themeSvc: themeSvc,
		cfgSvc:   cfgSvc,
	}
}

func (ctl *ThemeController) ListNewspaperThemes(c *gin.Context) {
	items, err := ctl.themeSvc.ListThemes(model.ThemeKindNewspaper, false)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, items)
}

func (ctl *ThemeController) ListPushThemes(c *gin.Context) {
	items, err := ctl.themeSvc.ListThemes(model.ThemeKindPush, false)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, items)
}

func (ctl *ThemeController) GetDetail(c *gin.Context) {
	detail, err := ctl.themeSvc.GetThemeDetail(c.Param("id"))
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, detail)
}

func (ctl *ThemeController) SaveConfig(c *gin.Context) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	if err := ctl.themeSvc.SaveThemeConfig(c.Param("id"), payload); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ThemeController) Enable(c *gin.Context) {
	if err := ctl.themeSvc.SetThemeEnabled(c.Param("id"), true); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ThemeController) Disable(c *gin.Context) {
	if err := ctl.themeSvc.SetThemeEnabled(c.Param("id"), false); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ThemeController) SetDefaultNewspaper(c *gin.Context) {
	if err := ctl.themeSvc.SetDefaultTheme(model.ThemeKindNewspaper, c.Param("id")); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ThemeController) SetDefaultPush(c *gin.Context) {
	if err := ctl.themeSvc.SetDefaultTheme(model.ThemeKindPush, c.Param("id")); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ThemeController) Reload(c *gin.Context) {
	if err := ctl.themeSvc.SyncAllThemes(); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *ThemeController) PreviewPush(c *gin.Context) {
	var overrides map[string]any
	_ = c.ShouldBindJSON(&overrides)
	res, err := ctl.themeSvc.PreviewPushTheme(c.Param("id"), overrides)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}

func (ctl *ThemeController) PublicNewspaperThemes(c *gin.Context) {
	if ctl.cfgSvc != nil && ctl.cfgSvc.GetNewspaperVisibility() != "public" {
		user, ok := security.CurrentUser(c)
		if !ok || user == nil || user.Status != model.UserStatusActive {
			common.RespondError(c, http.StatusUnauthorized, common.ErrAuthUnauthorized)
			return
		}
		if !security.HasPermission(c, database.PermNewspaperView) {
			common.RespondError(c, http.StatusForbidden, common.ErrNewspaperForbidden)
			return
		}
	}
	includeDisabled := c.Query("include_disabled") == "1" && security.HasPermission(c, database.PermFrontendConfigView)
	payload, err := ctl.themeSvc.NewspaperPayloadWithOptions(includeDisabled)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, payload)
}

func (ctl *ThemeController) ServeNewspaperThemeAsset(c *gin.Context) {
	themeID := strings.TrimSpace(c.Param("id"))
	desc, ok := ctl.themeSvc.Registry().Get(themeID)
	if !ok || desc.Kind != model.ThemeKindNewspaper || desc.Source != model.ThemeSourceExternal || desc.Dir == "" {
		c.Status(http.StatusNotFound)
		return
	}

	rel := strings.TrimPrefix(path.Clean("/"+c.Param("filepath")), "/")
	if rel == "" || rel == "." {
		rel = desc.Entry
		if rel == "" {
			rel = "index.html"
		}
	}

	absRoot, err := filepath.Abs(desc.Dir)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	target := filepath.Join(absRoot, filepath.FromSlash(rel))
	if !strings.HasPrefix(target, absRoot+string(filepath.Separator)) && target != absRoot {
		c.Status(http.StatusForbidden)
		return
	}
	info, err := os.Stat(target)
	if err != nil || info.IsDir() {
		c.Status(http.StatusNotFound)
		return
	}
	data, err := os.ReadFile(target)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	ctype := mime.TypeByExtension(filepath.Ext(target))
	if ctype == "" {
		ctype = http.DetectContentType(data)
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, ctype, data)
}
