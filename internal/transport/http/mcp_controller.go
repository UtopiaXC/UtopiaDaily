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
		"require_auth":    st.RequireAuth,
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
	var tokRec *model.MCPToken
	if st.RequireAuth {
		var err error
		tokRec, err = ctl.svc.AuthenticateRequest(extractMCPBearerToken(c))
		if err != nil {
			c.JSON(http.StatusUnauthorized, mcp.Response{
				JSONRPC: "2.0",
				Error:   &mcp.RPCError{Code: -32001, Message: "unauthorized MCP token"},
			})
			return
		}
	}

	actorKey := "ip:" + c.ClientIP()
	if tokRec != nil && tokRec.UserID > 0 {
		actorKey = fmt.Sprintf("user:%d", tokRec.UserID)
	}
	if allowed, _, retryAfter := ctl.svc.CheckRateLimit(actorKey); !allowed {
		c.Header("Retry-After", strconv.Itoa(retryAfter))
		c.JSON(http.StatusTooManyRequests, mcp.Response{
			JSONRPC: "2.0",
			Error:   &mcp.RPCError{Code: -32029, Message: "rate limit exceeded"},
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
	if ctl.roleRepo != nil {
		var isAdmin bool
		var allowedIDs []string
		if tokRec != nil && tokRec.UserID > 0 && ctl.userRepo != nil {
			if user, uErr := ctl.userRepo.FindByID(tokRec.UserID); uErr == nil && user != nil {
				roleName := ""
				if user.Role != nil {
					roleName = user.Role.Name
				}
				isAdmin, allowedIDs, _ = service.ResolveAllowedModuleSet(ctl.roleRepo, user.RoleID, roleName)
			}
		} else if guestRole, gErr := ctl.roleRepo.FindByName("guest"); gErr == nil && guestRole != nil {
			isAdmin, allowedIDs, _ = service.ResolveAllowedModuleSet(ctl.roleRepo, guestRole.ID, "guest")
		}
		reqCtx = mcp.WithModuleWhitelist(reqCtx, isAdmin, allowedIDs)
	}

	resp, isNotif := ctl.svc.HandleRequest(reqCtx, body)
	if isNotif {
		c.Status(http.StatusAccepted)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (ctl *MCPController) GetOverview(c *gin.Context) {
	overview, err := ctl.svc.GetOverview()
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
	if err := ctl.svc.ToggleToken(uint(id), req.IsEnabled); err != nil {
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
	if err := ctl.svc.DeleteToken(uint(id)); err != nil {
		common.RespondFromError(c, err)
		return
	}
	common.RespondSuccess(c, gin.H{"status": "ok"})
}
