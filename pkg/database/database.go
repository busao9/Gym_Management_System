package database

import (
	"log"

	"github.com/gym-management-system/configs"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDatabase 初始化数据库连接并返回DB实例
func InitDatabase(config *configs.Config) (*gorm.DB, error) {
	// 配置GORM日志器
	gormLogger := logger.Default
	if config.Server.Env == "development" {
		gormLogger = logger.Default.LogMode(logger.Info)
	}

	// 连接到数据库
	dsn := config.Database.DSN()
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, err
	}

	log.Println("数据库连接成功")
	return db, nil
}
