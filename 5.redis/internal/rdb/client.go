// Package rdb 给各课提供统一的 Redis 连接，避免每份 main 复制 Options。
// 各课仍是独立 package main，用 go run "目录/文件.go" 运行；本包作为模块内依赖被 import。
package rdb

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// Addr 返回 Redis 地址。可用 REDIS_ADDR 覆盖，默认本机 6379（与 docker-compose 对齐）。
func Addr() string {
	if v := os.Getenv("REDIS_ADDR"); v != "" {
		return v
	}
	return "127.0.0.1:6379"
}

// Connect 创建客户端，不 Ping。调用方必须 defer Close。
func Connect() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:         Addr(),
		Password:     os.Getenv("REDIS_PASSWORD"), // 本课 compose 无密码，留空即可
		DB:           0,                           // 学习固定用 0 号库
		DialTimeout:  3 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})
}

// TryConnect Ping 成功返回客户端；连不上则打印启动说明并返回 ok=false。
// 对齐 3.gorm 的 MySQL 课：未启动时退出码 0，方便按顺序学、不打断。
func TryConnect(ctx context.Context) (client *redis.Client, ok bool) {
	client = Connect()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		fmt.Println("未连上 Redis，请先启动：")
		fmt.Println("  cd 5.redis")
		fmt.Println("  docker compose up -d")
		fmt.Println("然后重新运行本文件。")
		fmt.Printf("原始错误: %v\n", err)
		return nil, false
	}
	return client, true
}

// Key 拼学习用 key，统一前缀 golearn:，避免和本机其它 Redis 数据混在一起。
// 例：Key("string", "user:1") → golearn:string:user:1
func Key(lesson, name string) string {
	return "golearn:" + lesson + ":" + name
}

// FlushPrefix 删掉某课前缀下的残留 key，让同一文件重复运行结果稳定。
// 【关键】生产禁用 KEYS，这里用 SCAN 游标迭代。
func FlushPrefix(ctx context.Context, client *redis.Client, prefix string) {
	if !strings.HasSuffix(prefix, ":") && !strings.HasSuffix(prefix, "*") {
		prefix += ":"
	}
	pattern := prefix
	if !strings.HasSuffix(pattern, "*") {
		pattern += "*"
	}
	var cursor uint64
	for {
		keys, next, err := client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			fmt.Printf("SCAN 清理失败: %v\n", err)
			return
		}
		if len(keys) > 0 {
			_ = client.Del(ctx, keys...).Err()
		}
		cursor = next
		if cursor == 0 {
			return
		}
	}
}
