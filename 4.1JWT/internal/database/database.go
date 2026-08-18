// Package database 负责建立 GORM 连接、自动迁移与演示数据。
package database

import (
	"errors"
	"fmt"
	"log"
	"time"

	"go_learn/jwt/internal/auth"
	"go_learn/jwt/internal/config"
	"go_learn/jwt/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DemoPassword 演示账号明文密码，仅用于本地学习，生产禁止硬编码。
const DemoPassword = "password123"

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

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}

// AutoMigrate 根据 model 结构体自动建表/补列（本阶段会给 users 加上 password_hash）。
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Article{},
		&model.Todo{},
	)
}

// Seed 插入带密码哈希的演示用户。已有数据时仍会给空密码用户补上哈希，方便从 4.project 同一库升级。
func Seed(db *gorm.DB) error {
	hash, err := auth.HashPassword(DemoPassword)
	if err != nil {
		return fmt.Errorf("演示密码哈希失败: %w", err)
	}

	users := []model.User{
		{Username: "alice", Email: "alice@example.com", PasswordHash: hash},
		{Username: "bob", Email: "bob@example.com", PasswordHash: hash},
	}

	for i := range users {
		var existing model.User
		err := db.Where("username = ?", users[i].Username).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := db.Create(&users[i]).Error; err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		users[i] = existing
		if existing.PasswordHash == "" {
			if err := db.Model(&existing).Update("password_hash", hash).Error; err != nil {
				return err
			}
			users[i].PasswordHash = hash
		}
	}

	var articleCount int64
	if err := db.Model(&model.Article{}).Count(&articleCount).Error; err != nil {
		return err
	}
	if articleCount == 0 {
		articles := []model.Article{
			{UserID: users[0].ID, Title: "Go 并发入门", Content: "goroutine 与 channel 是 Go 后端的核心。"},
			{UserID: users[0].ID, Title: "Gin 路由分组", Content: "按资源拆分 RegisterXxxRoutes 更清晰。"},
			{UserID: users[1].ID, Title: "JWT 鉴权", Content: "写接口必须带 Bearer Token，且只能改自己的资源。"},
		}
		if err := db.Create(&articles).Error; err != nil {
			return err
		}
	}

	var todoCount int64
	if err := db.Model(&model.Todo{}).Count(&todoCount).Error; err != nil {
		return err
	}
	if todoCount == 0 {
		todos := []model.Todo{
			{UserID: users[0].ID, Title: "完成 JWT 注册登录", Done: false},
			{UserID: users[0].ID, Title: "阅读鉴权中间件", Done: true},
			{UserID: users[1].ID, Title: "用 bob 账号试 403", Done: false},
		}
		if err := db.Create(&todos).Error; err != nil {
			return err
		}
	}

	log.Printf("[seed] 演示账号 alice / bob ，密码均为 %s", DemoPassword)
	return nil
}
