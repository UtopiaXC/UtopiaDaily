package http

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/mcp"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/UtopiaXC/UtopiaDaily/internal/security"
	"github.com/UtopiaXC/UtopiaDaily/internal/service"
	"github.com/gin-gonic/gin"
)

type MCPController struct {
	svc      *service.MCPService
	userRepo *repository.UserRepository
	roleRepo *repository.RoleRepository
}

func NewMCPController(svc *service.MCPService) *MCPController {
	return &MCPController{svc: svc}
}

func (ctl *MCPController) AttachAccessRepos(userRepo *repository.UserRepository, roleRepo *repository.RoleRepository) {
	ctl.userRepo = userRepo
	ctl.roleRepo = roleRepo
}

func extractMCPBearerToken(c *gin.Context) string {
	auth := strings.TrimSpace(c.GetHeader("Authorization"))
	if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	if xTok := strings.TrimSpace(c.GetHeader("X-MCP-Token")); xTok != "" {
		return xTok
	}
	return strings.TrimSpace(c.Query("token"))
}

func (ctl *MCPController) HandleProtocolGet(c *gin.Context) {
	st := ctl.svc.GetSettings()
	c.JSON(http.StatusOK, gin.H{
		"name":            "utopia-daily-mcp",
		"protocolVersion": mcp.ProtocolVersion,
		"transport":       "streamable-http",
		"endpoint":        "/mcp",
		"enabled":         st.Enabled,
		"require_auth":    true,
	})
}

func (ctl *MCPController) HandleProtocolPost(c *gin.Context) {
	st := ctl.svc.GetSettings()
	if !st.Enabled {
		c.JSON(http.StatusServiceUnavailable, mcp.Response{
			JSONRPC: "2.0",
			Error:   &mcp.RPCError{Code: -32000, Message: "MCP server is disabled"},
		})
		return
	}
	tokRec, err := ctl.svc.AuthenticateRequest(extractMCPBearerToken(c))
	if err != nil || tokRec == nil {
		c.JSON(http.StatusUnauthorized, mcp.Response{
			JSONRPC: "2.0",
			Error:   &mcp.RPCError{Code: -32001, Message: "unauthorized MCP token"},
		})
		return
	}

	rpmLimit := 5
	maxResults := 50
	isAdmin := false
	var allowedIDs []string

	if ctl.userRepo == nil {
		c.JSON(http.StatusUnauthorized, mcp.Response{
			JSONRPC: "2.0",
			Error:   &mcp.RPCError{Code: -32001, Message: "unauthorized MCP token"},
		})
		return
	}
	user, uErr := ctl.userRepo.FindByID(tokRec.UserID)
	if uErr != nil || user == nil || user.Status != model.UserStatusActive {
		c.JSON(http.StatusUnauthorized, mcp.Response{
			JSONRPC: "2.0",
			Error:   &mcp.RPCError{Code: -32001, Message: "user inactive or not found"},
		})
		return
	}

	roleName := ""
	if user.Role != nil {
		roleName = user.Role.Name
		rpmLimit = user.Role.MCPRateLimitRPM
		if user.Role.MCPMaxResults > 0 {
			maxResults = user.Role.MCPMaxResults
		}
	}
	if strings.EqualFold(roleName, "admin") {
		isAdmin = true
		if user.Role != nil && user.Role.MCPMaxResults <= 0 {
			maxResults = 1000
		}
	}
	if ctl.roleRepo != nil {
		isAdmin, allowedIDs, _ = service.ResolveAllowedModuleSet(ctl.roleRepo, user.RoleID, roleName)
	}

	actorKey := fmt.Sprintf("user:%d", user.ID)
	if allowed, _, retryAfter := ctl.svc.CheckRateLimitWithLimit(actorKey, rpmLimit); !allowed {
		c.Header("Retry-After", strconv.Itoa(retryAfter))
		c.JSON(http.StatusTooManyRequests, mcp.Response{
			JSONRPC: "2.0",
			Error:   &mcp.RPCError{Code: mcp.ErrCodeQuotaExceeded, Message: "rate limit exceeded"},
		})
		return
	}

	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 2<<20))
	if err != nil {
		c.JSON(http.StatusBadRequest, mcp.Response{
			JSONRPC: "2.0",
			Error:   &mcp.RPCError{Code: -32700, Message: "failed to read request body"},
		})
		return
	}

	reqCtx := c.Request.Context()
	reqCtx = mcp.WithModuleWhitelist(reqCtx, isAdmin, allowedIDs)
	reqCtx = mcp.WithRoleQuota(reqCtx, maxResults)

	resp, isNotif := ctl.svc.HandleRequest(reqCtx, body)
	if isNotif {
		c.Status(http.StatusAccepted)
		return
	}
	if resp != nil && resp.Error != nil && resp.Error.Code == mcp.ErrCodeQuotaExceeded {
		c.JSON(http.StatusTooManyRequests, resp)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func mcpActorMeta(c *gin.Context) (uint, bool) {
	u, ok := security.CurrentUser(c)
	if !ok || u == nil {
		return 0, false
	}
	isAdmin := u.Role != nil && strings.EqualFold(u.Role.Name, "admin")
	return u.ID, isAdmin
}

func (ctl *MCPController) GetOverview(c *gin.Context) {
	uid, isAdmin := mcpActorMeta(c)
	overview, err := ctl.svc.GetOverviewForUser(uid, isAdmin)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, overview)
}

func (ctl *MCPController) SaveSettings(c *gin.Context) {
	var req service.SaveMCPSettingsInput
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	res, err := ctl.svc.SaveSettings(req)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}

func (ctl *MCPController) CreateToken(c *gin.Context) {
	user, ok := security.CurrentUser(c)
	if !ok {
		common.RespondError(c, http.StatusUnauthorized, common.ErrAuthUnauthorized)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	res, err := ctl.svc.CreateToken(user.ID, req.Name)
	if err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, res)
}

func (ctl *MCPController) RenameToken(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	uid, isAdmin := mcpActorMeta(c)
	if err := ctl.svc.RenameToken(uid, isAdmin, uint(id), req.Name); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *MCPController) ToggleToken(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	var req struct {
		IsEnabled bool `json:"is_enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	uid, isAdmin := mcpActorMeta(c)
	if err := ctl.svc.ToggleToken(uid, isAdmin, uint(id), req.IsEnabled); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}

func (ctl *MCPController) DeleteToken(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		common.RespondError(c, http.StatusBadRequest, common.ErrValidationFailed)
		return
	}
	uid, isAdmin := mcpActorMeta(c)
	if err := ctl.svc.DeleteToken(uid, isAdmin, uint(id)); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}
