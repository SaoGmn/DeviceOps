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

type DeviceHandler struct {
	svc  *service.DeviceService
	rbac *middleware.ProjectRBACMiddlewareBuilder
}

func NewDeviceHandler(svc *service.DeviceService, rbac *middleware.ProjectRBACMiddlewareBuilder) *DeviceHandler {
	return &DeviceHandler{
		svc:  svc,
		rbac: rbac,
	}
}

func (h *DeviceHandler) RegisterRoutes(server *gin.Engine) {
	apiVersion := server.Group("/api/v1")
	devices := apiVersion.Group("/projects/:id/devices")
	devices.POST("", h.rbac.Build(domain.ActionDeviceCreate), h.Create)
	devices.GET("", h.rbac.Build(domain.ActionDeviceRead), h.List)
	devices.GET("/:device_id", h.rbac.Build(domain.ActionDeviceRead), h.Get)
	devices.PUT("/:device_id", h.rbac.Build(domain.ActionDeviceUpdate), h.Update)
	devices.DELETE("/:device_id", h.rbac.Build(domain.ActionDeviceDelete), h.Delete)
}

func (h *DeviceHandler) Create(ctx *gin.Context) {
	projectID, err := parseIDParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid project id"})
		return
	}
	var cmd service.CreateDeviceCommand
	if err = ctx.ShouldBindJSON(&cmd); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
		return
	}
	if cmd.Name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "name is required"})
		return
	}
	cmd.ProjectID = projectID
	d, err := h.svc.Create(ctx, cmd.ProjectID, cmd.Name, cmd.Description)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrProjectNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"message": "project not found"})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message":   "device created",
		"device_id": d.Id,
	})
}

func (h *DeviceHandler) List(ctx *gin.Context) {
	projectID, err := parseIDParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid project id"})
		return
	}
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(ctx.DefaultQuery("size", "20"))
	devices, err := h.svc.ListByProject(ctx, projectID, page, size)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "ok",
		"data":    devices,
	})
}

func (h *DeviceHandler) Get(ctx *gin.Context) {
	projectID, err := parseIDParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid project id"})
		return
	}
	deviceID, err := parseIDParam(ctx, "device_id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid device id"})
		return
	}
	d, err := h.svc.GetByID(ctx, projectID, deviceID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrDeviceNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"message": "device not found"})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message": "ok",
		"data":    d,
	})
}

func (h *DeviceHandler) Update(ctx *gin.Context) {
	projectID, err := parseIDParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid project id"})
		return
	}
	deviceID, err := parseIDParam(ctx, "device_id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid device id"})
		return
	}
	var cmd service.UpdateDeviceCommand
	if err = ctx.ShouldBindJSON(&cmd); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
		return
	}
	cmd.ProjectID = projectID
	cmd.DeviceID = deviceID
	err = h.svc.Update(ctx, cmd)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrDeviceNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"message": "device not found"})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "device updated"})
}

func (h *DeviceHandler) Delete(ctx *gin.Context) {
	projectID, err := parseIDParam(ctx, "id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid project id"})
		return
	}
	deviceID, err := parseIDParam(ctx, "device_id")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid device id"})
		return
	}
	err = h.svc.Delete(ctx, projectID, deviceID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrDeviceNotFound):
			ctx.JSON(http.StatusNotFound, gin.H{"message": "device not found"})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "device deleted"})
}
