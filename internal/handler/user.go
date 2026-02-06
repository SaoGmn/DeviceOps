package handler

import (
	"github.com/SaoGmn/deviceops/internal/service"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{
		svc: svc,
	}

}

func (h *UserHandler) RegisterRoutes(server *gin.Engine) {
	uv := server.Group("/api/v1")
	ug := uv.Group("/users")
	ug.POST("", h.signup)
}

func (h *UserHandler) signup(ctx *gin.Context) {

}
func (h *UserHandler) login(ctx *gin.Context) {

}
func (h *UserHandler) profile(ctx *gin.Context) {

}
func (h *UserHandler) edit(ctx *gin.Context) {

}
