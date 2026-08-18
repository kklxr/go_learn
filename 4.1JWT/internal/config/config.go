// Package config 读取环境变量，提供数据库、JWT 与服务配置。
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config 聚合应用运行所需的配置项。
type Config struct {
	Port     string // HTTP 监听端口
	GinMode  string // Gin 运行模式：debug / release
	Seed     bool   // 是否在启动时插入演示数据
	Database DBConfig
	JWT      JWTConfig
}

// DBConfig MySQL 连接参数。
type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
}

// JWTConfig Access / Refresh 双 Token 的密钥与有效期。
type JWTConfig struct {
	Secret     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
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
		JWT: JWTConfig{
			// 开发默认值方便跑通；生产必须换成足够长的随机串。
			Secret:     getEnv("JWT_SECRET", "go-learn-jwt-dev-secret-change-me"),
			AccessTTL:  parseDuration("JWT_ACCESS_TTL", 2*time.Hour),
			RefreshTTL: parseDuration("JWT_REFRESH_TTL", 168*time.Hour), // 7 天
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

func parseDuration(key string, fallback time.Duration) time.Duration {
	raw := getEnv(key, "")
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}
