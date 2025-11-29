package model

import (
	"banjiguanli/backend/config"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() error {
	var err error

	// 连接数据库
	DB, err = gorm.Open(sqlite.Open(config.AppConfig.DBPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return err
	}

	// 自动迁移数据库模型
	log.Println("正在迁移数据库模型...")
	err = DB.AutoMigrate(
		&User{},
		&Class{},
		&Student{},
		&Seat{},
		&Violation{},
		&Reward{},
		&Leave{},
		&ViolationType{},
		&RewardType{},
	)
	if err != nil {
		return err
	}

	log.Println("数据库迁移完成")
	return nil
}