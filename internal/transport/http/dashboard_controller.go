package http

import (
	"strconv"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/config"
	"github.com/UtopiaXC/UtopiaDaily/internal/database"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/UtopiaXC/UtopiaDaily/internal/security"
	"github.com/UtopiaXC/UtopiaDaily/internal/service"
	"github.com/gin-gonic/gin"
)

type MenuItem struct {
	ID    string `json:"id"`
	Icon  string `json:"icon"`
	Label string `json:"label"`
	Group string `json:"group"`
}

type DashboardController struct {
	modRepo     *repository.ModuleRepository
	scraperRepo *repository.ScraperRepository
	eventRepo   *repository.EventRepository
	cfgSvc      *service.ConfigService
}

func NewDashboardController(
	modRepo *repository.ModuleRepository,
	scraperRepo *repository.ScraperRepository,
	eventRepo *repository.EventRepository,
	cfgSvc *service.ConfigService,
) *DashboardController {
	return &DashboardController{
		modRepo:     modRepo,
		scraperRepo: scraperRepo,
		eventRepo:   eventRepo,
		cfgSvc:      cfgSvc,
	}
}

func (ctl *DashboardController) LayoutMenu(c *gin.Context) {
	candidates := []struct {
		id    string
		icon  string
		perm  string
		group string
	}{
		{id: "overview", icon: "dashboard", perm: database.PermSystemStatusView, group: "admin"},
		{id: "system_config", icon: "settings", perm: database.PermSystemConfigView, group: "admin"},
		{id: "user_manager", icon: "people", perm: database.PermUserManagerView, group: "admin"},
		{id: "frontend_config", icon: "newspaper", perm: database.PermFrontendConfigView, group: "admin"},
		{id: "scraper_modules", icon: "cloud_download", perm: database.PermScraperView, group: "admin"},
		{id: "classification", icon: "auto_awesome", perm: database.PermClassificationView, group: "admin"},
		{id: "push_modules", icon: "send", perm: database.PermPushModuleView, group: "admin"},
		{id: "data_manager", icon: "inventory_2", perm: database.PermDataView, group: "admin"},
		{id: "schedule", icon: "schedule", perm: database.PermScheduleView, group: "admin"},
		{id: "user_settings", icon: "manage_accounts", perm: "", group: "personal"},
		{id: "user_push", icon: "mark_email_unread", perm: database.PermUserPushSettings, group: "personal"},
		{id: "mcp", icon: "hub", perm: database.PermMCPView, group: "personal"},
	}

	menu := make([]MenuItem, 0, len(candidates))
	for _, item := range candidates {
		if item.perm == "" || security.HasPermission(c, item.perm) {
			menu = append(menu, MenuItem{
				ID:    item.id,
				Icon:  item.icon,
				Label: "menu." + item.id,
				Group: item.group,
			})
		}
	}
	common.RespondSuccess(c, gin.H{"menu": menu})
}

func (ctl *DashboardController) Overview(c *gin.Context) {
	activeMods, _ := ctl.modRepo.CountEnabled()
	articles, _ := ctl.scraperRepo.CountResults()
	clsSlot := ctl.cfgSvc.GetClassificationSlot()

	common.RespondSuccess(c, gin.H{
		"api_status":          "online",
		"db_status":           "connected",
		"version":             config.Version,
		"active_modules":      activeMods,
		"scraped_articles":    articles,
		"classification_slot": clsSlot,
	})
}

func (ctl *DashboardController) Events(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "15"))

	items, total, err := ctl.eventRepo.Query(repository.EventQueryParams{
		Page:     page,
		PageSize: pageSize,
		Level:    c.Query("level"),
		Category: c.Query("category"),
		Search:   c.Query("search"),
		Date:     c.Query("date"),
		SortBy:   c.DefaultQuery("sort_by", "created_at"),
		Order:    c.DefaultQuery("order", "desc"),
	})
	if err != nil {
		common.RespondError(c, 500, common.ErrDatabaseError)
		return
	}
	cats, _ := ctl.eventRepo.DistinctCategories()
	common.RespondSuccess(c, gin.H{
		"items":      items,
		"total":      total,
		"page":       page,
		"page_size":  pageSize,
		"categories": cats,
	})
}

func (ctl *DashboardController) CheckUpdate(c *gin.Context) {
	includePre := c.Query("include_prerelease") == "true" || c.Query("include_prerelease") == "1"
	res, err := ctl.cfgSvc.CheckSystemUpdate(c.Request.Context(), includePre)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}
