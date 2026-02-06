package handler

import (
	"errors"
	"net/http"

	"github.com/SaoGmn/deviceops/internal/service"
	regexp "github.com/dlclark/regexp2"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthHandler struct {
	svc         *service.AuthService
	emailExp    *regexp.Regexp
	passwordExp *regexp.Regexp
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	const (
		emailRegexPattern    = `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
		passwordRegexPattern = `^(?=.*\d)(?=.*[!@#$%^&*(),.?":{}|<>]).{8,}$`
	)
	return &AuthHandler{
		svc:         svc,
		emailExp:    regexp.MustCompile(emailRegexPattern, regexp.None),
		passwordExp: regexp.MustCompile(passwordRegexPattern, regexp.None),
	}
}

func (h *AuthHandler) RegisterRoutes(server *gin.Engine) {
	apiVersion := server.Group("/api/v1")
	auth := apiVersion.Group("/auth")
	auth.POST("/register", h.Register)
	auth.POST("/login", h.login)
}

func (h *AuthHandler) Register(ctx *gin.Context) {
	type RegisterReq struct {
		Email    string
		Password string
	}
	var req RegisterReq
	err := ctx.Bind(&req)
	if err != nil {
		ctx.Status(http.StatusInternalServerError)
		return
	}
	//检查邮箱格式
	ok, err := h.emailExp.MatchString(req.Email)
	if err != nil {
		ctx.Status(http.StatusInternalServerError)
		return
	}
	if !ok {
		ctx.String(http.StatusBadRequest, "非法邮箱")
		return
	}
	//检查密码格式
	ok, err = h.passwordExp.MatchString(req.Password)
	if err != nil {
		ctx.Status(http.StatusInternalServerError)
		return
	}
	if !ok {
		ctx.String(http.StatusBadRequest, "密码必须包含数字，特殊字符，不少于8位")
		return
	}
	//调用service层服务
	err = h.svc.Register(ctx, service.RegisterCommand{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		if errors.Is(err, service.ErrEmailAlreadyExists) {
			ctx.String(http.StatusConflict, "邮箱已被注册")
			return
		}
	}
	ctx.String(http.StatusOK, "注册成功")
}

func (h *AuthHandler) login(ctx *gin.Context) {

}

type TokenClaims struct {
	jwt.RegisteredClaims
	Uid int64
}
