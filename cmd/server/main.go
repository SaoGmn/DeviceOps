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

type AppDependencies struct {
	BaseRepo       *repository.BaseRepository
	ProjectRepo     *repository.ProjectRepository
	ProjectMemberRepo *repository.ProjectMemberRepository
	UserRepo        *repository.UserRepository
	DeviceRepo      *repository.DeviceRepository
}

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
	baseRepo := repository.NewBaseRepository(db)

	deps := &AppDependencies{
		BaseRepo:       &baseRepo,
		ProjectRepo:     repository.NewProjectRepository(&baseRepo),
		ProjectMemberRepo: repository.NewProjectMemberRepository(&baseRepo),
		UserRepo:        repository.NewUserRepository(&baseRepo),
		DeviceRepo:      repository.NewDeviceRepository(&baseRepo),
	}

	server := gin.Default()

	// CORS中间件
	server.Use(cors.New(cors.Config{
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

	// JWT鉴权中间件
	server.Use(middleware.NewLoginMiddlewareBuilder().IgnorePaths(
		"/api/v1/auth/register",
		"/api/v1/auth/login",
		"/api/v1/auth/refresh",
	).Build())

	// 注册路由
	initAuth(deps, rdb).RegisterRoutes(server)
	initProject(deps).RegisterRoutes(server)
	initDevice(deps).RegisterRoutes(server)

	return server
}

func initAuth(deps *AppDependencies, rdb redis.Cmdable) *handler.AuthHandler {
	jwt := jwtinfra.NewJWTManager("my-secret-key")
	tokenStore := repository.NewRedisRefreshTokenStore(rdb)
	svc := service.NewAuthService(deps.UserRepo, jwt, tokenStore)
	return handler.NewAuthHandler(svc)
}

func initProject(deps *AppDependencies) *handler.ProjectHandler {
	svc := service.NewProjectService(deps.ProjectRepo, deps.ProjectMemberRepo, deps.UserRepo)
	rbac := middleware.NewProjectRBACMiddlewareBuilder(deps.ProjectMemberRepo)
	return handler.NewProjectHandler(svc, rbac)
}

func initDevice(deps *AppDependencies) *handler.DeviceHandler {
	svc := service.NewDeviceService(deps.ProjectRepo, deps.DeviceRepo)
	rbac := middleware.NewProjectRBACMiddlewareBuilder(deps.ProjectMemberRepo)
	return handler.NewDeviceHandler(svc, rbac)
}
