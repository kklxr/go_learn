/*
本节：安装与连接

学什么
  用 go-redis v9 创建 Client、Ping，并看清 Options 里和连接相关的旋钮。

语法
  rdb := redis.NewClient(&redis.Options{
      Addr:     "127.0.0.1:6379",
      Password: "",
      DB:       0,
  })
  defer rdb.Close()
  err := rdb.Ping(ctx).Err()

掌握
  1. go-redis v9 每个命令第一个参数都是 context.Context（对齐 2.backend 的 context 课）
  2. Addr / Password / DB 三件套就能连上本课 compose
  3. Ping 通了才算真连上；NewClient 本身只是建对象，不会立刻拨号失败

关键点
  - NewClient 不会在这一行报「连不上」；第一次发命令（或 Ping）才真正握手
  - 用完 Close，学习 demo 用 defer 即可；长期进程在优雅退出时关
  - 本课无密码；生产必须 requirepass 或 ACL，且不要把密码写进仓库

对照：https://redis.uptrace.dev/guide/go-redis.html
官方客户端：https://github.com/redis/go-redis
*/
package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"go_learn/redis/internal/rdb"
)

func main() {
	ctx := context.Background()

	// 【关键】Options 在 NewClient 时定死；后面改字段不会影响已建连接。
	client := redis.NewClient(&redis.Options{
		Addr:         rdb.Addr(),
		Password:     "",
		DB:           0,
		DialTimeout:  3 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10, // 连接池大小；单课 demo 用默认也行，这里显式写出方便对照
	})
	defer client.Close()

	pong, err := client.Ping(ctx).Result()
	if err != nil {
		fmt.Println("未连上 Redis，请先启动：")
		fmt.Println("  cd 5.redis")
		fmt.Println("  docker compose up -d")
		fmt.Printf("原始错误: %v\n", err)
		return
	}

	fmt.Printf("Ping = %s  Addr = %s\n", pong, rdb.Addr())

	info, err := client.Info(ctx, "server").Result()
	if err != nil {
		fmt.Printf("INFO 失败: %v\n", err)
		return
	}
	// INFO 返回的是一大段文本，只挑 redis_version 这一行。
	for _, line := range strings.Split(info, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "redis_version:") {
			fmt.Println("服务器", line)
			break
		}
	}
	fmt.Println("连接成功。下一课开始认 key 和 TTL。")
}

/*
运行：
  cd 5.redis
  docker compose up -d
  go run "01_入门/02_安装与连接.go"

预期：Ping = PONG，并打印 redis_version。
常见失败：6379 被本机其它 Redis 占用（连上的不是 golearn-redis）；容器还在拉镜像。
小练习：把 REDIS_ADDR 设成 127.0.0.1:6380 再跑，应打印「未连上」而不是 panic。
*/
