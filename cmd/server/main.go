package main

import (
	"github.com/SaoGmn/deviceops/config/config"
	"github.com/SaoGmn/deviceops/internal/handler"
	"github.com/SaoGmn/deviceops/internal/logger"
	"github.com/SaoGmn/deviceops/internal/repository"
	"github.com/SaoGmn/deviceops/internal/repository/dao"
	"github.com/SaoGmn/deviceops/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	logger.Init(true)
	server := initWebServer()
	defer logger.L.Sync()
	server.Run(":8080")
}

func initDB() *gorm.DB {
	db, err := gorm.Open(mysql.Open(config.Config.DB.DSN))
	if err != nil {
		panic(err)
	}
	return db
}

func initWebServer() *gin.Engine {
	server := gin.Default()
	//启动各种中间件
	return server
}

func initUser(db *gorm.DB) *handler.UserHandler {
	ud := dao.NewUserDao(db)
	repo := repository.NewUserRepository(ud)
	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)
	return h
}
