package middleware

import (
	"net/http"
	"strings"

	jwtinfra "github.com/SaoGmn/deviceops/internal/infra/jwt"
	"github.com/SaoGmn/deviceops/internal/infra/logger"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

type LoginMiddlewareBuilder struct {
	ignoredPaths []string
}

func NewLoginMiddlewareBuilder() *LoginMiddlewareBuilder {
	return &LoginMiddlewareBuilder{}
}

func (l *LoginMiddlewareBuilder) IgnorePaths(paths ...string) *LoginMiddlewareBuilder {
	for _, p := range paths {
		l.ignoredPaths = append(l.ignoredPaths, p)
	}
	return l
}

func (l *LoginMiddlewareBuilder) Build() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		log := logger.GetLoggerFromContext(ctx)
		for _, p := range l.ignoredPaths {
			if p == ctx.Request.URL.Path {
				ctx.Next()
				return
			}
		}
		tokenHeader := ctx.GetHeader("Authorization")
		if tokenHeader == "" {
			//没有登录
			ctx.AbortWithStatus(http.StatusUnauthorized)
			log.Warn("request without token")
			return
		}
		segs := strings.Split(tokenHeader, " ")
		if len(segs) != 2 || segs[0] != "Bearer" {
			//header格式不对
			ctx.AbortWithStatus(http.StatusUnauthorized)
			log.Warn("invalid token format")
			return
		}
		tokenStr := segs[1]
		claims := &jwtinfra.TokenClaims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (any, error) {
			return []byte("my-secret-key"), nil
		})
		if err != nil {
			//没登录
			ctx.AbortWithStatus(http.StatusUnauthorized)
			log.Warn("token parse failed",
				zap.Error(err))
			return
		}
		//err为nil
		if token == nil || !token.Valid {
			//没登录
			ctx.AbortWithStatus(http.StatusUnauthorized)
			log.Warn("invalid token")
			return
		}
		ctx.Set("claims", token.Claims)
		ctx.Set("usrId", claims.Uid)
		ctx.Next()
	}
}
