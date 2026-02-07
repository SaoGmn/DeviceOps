package main

import (
	"github.com/SaoGmn/deviceops/config/config"
	"github.com/SaoGmn/deviceops/internal/handler"
	"github.com/SaoGmn/deviceops/internal/logger"
	"github.com/SaoGmn/deviceops/internal/middleware"
	"github.com/SaoGmn/deviceops/internal/repository"
	"github.com/SaoGmn/deviceops/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	logger.Init(true)
	db := initDB()
	server := initWebServer(db)
	defer logger.L.Sync()
	server.Run(":8080")
}

func initWebServer(db *gorm.DB) *gin.Engine {
	server := gin.Default()
	//启动各种中间件
	//jwt鉴权
	server.Use(middleware.NewLoginMiddlewareBuilder().IgnorePaths("/api/v1/auth/register", "/api/v1/auth/login").Build())

	ah := initAuth(db)
	ah.RegisterRoutes(server)
	return server
}

func initDB() *gorm.DB {
	db, err := gorm.Open(mysql.Open(config.Config.DB.DSN))
	if err != nil {
		panic(err)
	}
	err = db.AutoMigrate(&repository.UserModel{})
	if err != nil {
		panic(err)
	}
	return db
}

func initAuth(db *gorm.DB) *handler.AuthHandler {
	repo := repository.NewUserRepository(db)
	svc := service.NewAuthService(repo)
	h := handler.NewAuthHandler(svc)
	return h
}

func initUser(db *gorm.DB) *handler.UserHandler {
	repo := repository.NewUserRepository(db)
	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)
	return h
}
