package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/SaoGmn/deviceops/internal/domain"
	"github.com/SaoGmn/deviceops/internal/middleware"
	"github.com/SaoGmn/deviceops/internal/service"
	"github.com/gin-gonic/gin"
)

type ProjectHandler struct {
	svc  *service.ProjectService
	rbac *middleware.ProjectRBACMiddlewareBuilder
}

func NewProjectHandler(svc *service.ProjectService, rbac *middleware.ProjectRBACMiddlewareBuilder) *ProjectHandler {
	return &ProjectHandler{
		svc:  svc,
		rbac: rbac,
	}
}

func (h *ProjectHandler) RegisterRoutes(server *gin.Engine) {
	apiVersion := server.Group("/api/v1")
	projects := apiVersion.Group("/projects")
	// 创建项目：由当前登录用户创建新项目并默认成为成员
	projects.POST("", h.Create)
	// 项目列表：查询当前登录用户可访问的项目集合
	projects.GET("", h.List)
	// 添加成员：向指定项目新增成员并设置项目角色
	projects.POST("/:id/members", h.rbac.Build(domain.ActionProjectMemberAdd), h.AddMember)
	// 移除成员：从指定项目移除某个成员
	projects.DELETE("/:id/members/:user_id", h.rbac.Build(domain.ActionProjectMemberRemove), h.RemoveMember)
}

func (h *ProjectHandler) Create(ctx *gin.Context) {
	type Req struct {
		Name string `json:"name"`
	}
	var req Req
	if err := ctx.ShouldBindJSON(&req); err != nil || req.Name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request body",
		})
		return
	}
	uid, ok := getUserID(ctx)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "unauthorized",
		})
		return
	}
	p, err := h.svc.CreateProject(ctx, req.Name, uid)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message":    "project created",
		"project_id": p.Id,
	})
}

func (h *ProjectHandler) List(ctx *gin.Context) {
	uid, ok := getUserID(ctx)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"message": "unauthorized",
		})
		return
	}
	projects, err := h.svc.ListProjectsByUser(ctx, uid)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "ok",
		"data":    projects,
	})
}

func (h *ProjectHandler) AddMember(ctx *gin.Context) {
	projectID, err := parseIDParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid project id",
		})
		return
	}
	type Req struct {
		UserID int64  `json:"user_id"`
		Role   string `json:"role"`
	}
	var req Req
	if err := ctx.ShouldBindJSON(&req); err != nil || req.UserID <= 0 || req.Role == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request body",
		})
		return
	}
	err = h.svc.AddMember(ctx, projectID, req.UserID, domain.Role(req.Role))
	if err != nil {
		switch {
		case errors.Is(err, service.ErrProjectNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"message": "project not found"})
		case errors.Is(err, service.ErrUserNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
		case errors.Is(err, service.ErrProjectMemberExists):
			ctx.JSON(http.StatusConflict, gin.H{"message": "project member already exists"})
		case errors.Is(err, service.ErrInvalidProjectRole):
			ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid project role"})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "member added",
	})
}

func (h *ProjectHandler) RemoveMember(ctx *gin.Context) {
	projectID, err := parseIDParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid project id",
		})
		return
	}
	userID, err := parseIDParam(ctx, "user_id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid user id",
		})
		return
	}
	err = h.svc.RemoveMember(ctx, projectID, userID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrProjectMemberNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"message": "project member not found"})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "member removed",
	})
}

func parseIDParam(ctx *gin.Context, name string) (int64, error) {
	return strconv.ParseInt(ctx.Param(name), 10, 64)
}

func getUserID(ctx *gin.Context) (int64, bool) {
	uidAny, ok := ctx.Get("usrId")
	if !ok {
		return 0, false
	}
	uid, ok := uidAny.(int64)
	return uid, ok
}
