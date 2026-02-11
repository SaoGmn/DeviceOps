package mysql

import (
	"github.com/SaoGmn/deviceops/config/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func NewClient() *gorm.DB {
	db, err := gorm.Open(mysql.Open(config.Config.DB.DSN))
	if err != nil {
		panic(err)
	}
	return db
}
