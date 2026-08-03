// Package config 读取环境变量，提供数据库与服务配置。
// 第一阶段刻意保持简单；第二阶段会引入 viper 统一管理。
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config 聚合应用运行所需的配置项。
type Config struct {
	Port     string // HTTP 监听端口
	GinMode  string // Gin 运行模式：debug / release
	Seed     bool   // 是否在启动时插入演示数据
	Database DBConfig
}

// DBConfig MySQL 连接参数。
type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
}

// Load 从环境变量加载配置，未设置时使用与 docker-compose 一致的默认值。
func Load() Config {
	dbPort, _ := strconv.Atoi(getEnv("DB_PORT", "3306"))
	return Config{
		Port:    getEnv("PORT", "8080"),
		GinMode: getEnv("GIN_MODE", "debug"),
		Seed:    getEnv("SEED", "false") == "true",
		Database: DBConfig{
			Host:     getEnv("DB_HOST", "127.0.0.1"),
			Port:     dbPort,
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", "root"),
			Name:     getEnv("DB_NAME", "golearn"),
		},
	}
}

// DSN 生成 GORM MySQL 驱动使用的连接串。
func (d DBConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		d.User, d.Password, d.Host, d.Port, d.Name)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
