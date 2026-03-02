package main

import (
	"strings"
	"time"

	"github.com/SaoGmn/deviceops/internal/domain"
	"github.com/SaoGmn/deviceops/internal/handler"
	jwtinfra "github.com/SaoGmn/deviceops/internal/infra/jwt"
	"github.com/SaoGmn/deviceops/internal/infra/logger"
	"github.com/SaoGmn/deviceops/internal/infra/mysql"
	redissotre "github.com/SaoGmn/deviceops/internal/infra/redis"
	"github.com/SaoGmn/deviceops/internal/middleware"
	"github.com/SaoGmn/deviceops/internal/repository"
	"github.com/SaoGmn/deviceops/internal/service"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func main() {
	logger.Init(true)
	defer logger.L.Sync()
	db := mysql.NewClient()
	err := db.AutoMigrate(&domain.User{}, &domain.Project{}, &domain.ProjectMember{}, &domain.Device{})
	if err != nil {
		panic(err)
	}
	rdb := redissotre.NewClient()
	server := initWebServer(db, rdb)
	server.Run(":8080")
}

func initWebServer(db *gorm.DB, rdb redis.Cmdable) *gin.Engine {
	server := gin.Default()
	//启动各种中间件
	server.Use(cors.New(cors.Config{
		//AllowMethods:     []string{"PUT", "PATCH"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
		AllowOriginFunc: func(origin string) bool {
			if strings.HasPrefix(origin, "http://localhost") {
				return true
			}
			return false
		},
		MaxAge: 12 * time.Hour,
	}))
	//jwt鉴权
	server.Use(middleware.NewLoginMiddlewareBuilder().IgnorePaths(
		"/api/v1/auth/register",
		"/api/v1/auth/login",
		"/api/v1/auth/refresh",
	).Build())
	ah := initAuth(db, rdb)
	ah.RegisterRoutes(server)
	ph := initProject(db)
	ph.RegisterRoutes(server)
	dh := initDevice(db)
	dh.RegisterRoutes(server)
	return server
}

func initAuth(db *gorm.DB, rdb redis.Cmdable) *handler.AuthHandler {
	repo := repository.NewUserRepository(db)
	jwt := jwtinfra.NewJWTManager("my-secret-key")
	tokenStore := repository.NewRedisRefreshTokenStore(rdb)
	svc := service.NewAuthService(repo, jwt, tokenStore)
	h := handler.NewAuthHandler(svc)
	return h
}

func initUser(db *gorm.DB) *handler.UserHandler {
	repo := repository.NewUserRepository(db)
	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)
	return h
}

func initProject(db *gorm.DB) *handler.ProjectHandler {
	projectRepo := repository.NewProjectRepository(db)
	projectMemberRepo := repository.NewProjectMemberRepository(db)
	userRepo := repository.NewUserRepository(db)
	svc := service.NewProjectService(projectRepo, projectMemberRepo, userRepo)
	rbac := middleware.NewProjectRBACMiddlewareBuilder(projectMemberRepo)
	return handler.NewProjectHandler(svc, rbac)
}

func initDevice(db *gorm.DB) *handler.DeviceHandler {
	projectRepo := repository.NewProjectRepository(db)
	projectMemberRepo := repository.NewProjectMemberRepository(db)
	deviceRepo := repository.NewDeviceRepository(db)
	svc := service.NewDeviceService(projectRepo, deviceRepo)
	rbac := middleware.NewProjectRBACMiddlewareBuilder(projectMemberRepo)
	return handler.NewDeviceHandler(svc, rbac)
}
