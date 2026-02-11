package handler

import (
	"errors"
	"net/http"

	"github.com/SaoGmn/deviceops/internal/infra/token"
	"github.com/SaoGmn/deviceops/internal/service"
	regexp "github.com/dlclark/regexp2"
	"github.com/gin-gonic/gin"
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
	auth.POST("/login", h.Login)
	auth.POST("/refresh", h.Refresh)
	server.GET("/test", func(context *gin.Context) {
		context.String(http.StatusOK, "hello")
		return
	})
}

func (h *AuthHandler) Register(ctx *gin.Context) {
	type RegisterReq struct {
		Email    string
		Password string
	}
	var req RegisterReq
	err := ctx.Bind(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		return
	}
	//检查邮箱格式
	ok, err := h.emailExp.MatchString(req.Email)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		return
	}
	if !ok {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid email",
		})
		return
	}
	//检查密码格式
	ok, err = h.passwordExp.MatchString(req.Password)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		return
	}
	if !ok {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "password must include a digit and a special character, at least 8 chars",
		})
		return
	}
	//调用service层服务
	err = h.svc.Register(ctx, service.RegisterCommand{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		if errors.Is(err, service.ErrEmailAlreadyExists) {
			ctx.JSON(http.StatusConflict, gin.H{
				"message": "email already registered",
			})
			return
		}
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "register success"})
	return
}

func (h *AuthHandler) Login(ctx *gin.Context) {
	type LoginReq struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	var req LoginReq
	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid request body",
		})
		return
	}
	loginRes, err := h.svc.Login(ctx, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidUserOrPassword) {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"message": "invalid email or password",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		return
	}

	//写响应
	ctx.SetCookie("refresh_token", loginRes.RefreshTokenStr, 7*24*3600, "/api/v1/auth", "", true, true)
	ctx.JSON(http.StatusOK, gin.H{
		"message":      "login success",
		"access_token": loginRes.AccessTokenStr,
	})
	return
}

func (h *AuthHandler) Refresh(ctx *gin.Context) {
	refreshToken, err := ctx.Cookie("refresh_token")
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"message": "invalid refresh token",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		return
	}
	refreshTokenHash := token.HashToken(refreshToken)
	accessToken, err := h.svc.Refresh(ctx, refreshTokenHash)
	if err != nil {
		if errors.Is(err, service.ErrInvalidRefreshToken) {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"message": "invalid refresh token",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"message":      "refresh success",
		"access_token": accessToken,
	})
	return
}
