// Package database 负责建立 GORM 连接、自动迁移与演示数据。
package database

import (
	"fmt"
	"log"
	"time"

	"go_learn/project/internal/config"
	"go_learn/project/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect 打开 MySQL 连接并配置 GORM。
func Connect(cfg config.DBConfig) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		// 开发阶段打印 SQL，便于对照学习
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取底层 sql.DB 失败: %w", err)
	}

	// 连接池参数：第一阶段了解即可，生产环境按 QPS 调优
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}

// AutoMigrate 根据 model 结构体自动建表/补列。
// 等价 SQL 见 migrations/001_init.sql；生产推荐 goose 做版本化迁移。
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Article{},
		&model.Todo{},
	)
}

// Seed 插入演示数据，便于 curl 测试；重复启动不会重复插入（按 username 判断）。
func Seed(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.User{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		log.Println("[seed] 已有数据，跳过演示数据插入")
		return nil
	}

	users := []model.User{
		{Username: "alice", Email: "alice@example.com"},
		{Username: "bob", Email: "bob@example.com"},
	}
	if err := db.Create(&users).Error; err != nil {
		return err
	}

	articles := []model.Article{
		{UserID: users[0].ID, Title: "Go 并发入门", Content: "goroutine 与 channel 是 Go 后端的核心。"},
		{UserID: users[0].ID, Title: "Gin 路由分组", Content: "按资源拆分 RegisterXxxRoutes 更清晰。"},
		{UserID: users[1].ID, Title: "GORM 软删除", Content: "DeletedAt 字段让 DELETE 变成可恢复的软删。"},
	}
	if err := db.Create(&articles).Error; err != nil {
		return err
	}

	todos := []model.Todo{
		{UserID: users[0].ID, Title: "完成第一阶段 CRUD", Done: false},
		{UserID: users[0].ID, Title: "阅读 repository 层代码", Done: true},
		{UserID: users[1].ID, Title: "尝试添加 Comment 资源", Done: false},
	}
	if err := db.Create(&todos).Error; err != nil {
		return err
	}

	log.Println("[seed] 演示数据插入完成：2 用户、3 文章、3 待办")
	return nil
}
