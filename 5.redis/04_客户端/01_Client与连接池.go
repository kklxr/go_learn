/*
本节：Client 与连接池

学什么
  生产里 Redis 客户端是长活对象：连一次、池化复用，不要每个请求 NewClient。

语法
  rdb := redis.NewClient(&redis.Options{
      Addr:         "127.0.0.1:6379",
      PoolSize:     10,
      MinIdleConns: 2,
      DialTimeout:  3 * time.Second,
      ReadTimeout:  3 * time.Second,
      WriteTimeout: 3 * time.Second,
      PoolTimeout:  4 * time.Second,
  })
  defer rdb.Close()
  stats := rdb.PoolStats()

掌握
  1. 一个进程一个 *redis.Client（或按 DB/集群拆），放在 database 层类似 GORM 的 *gorm.DB
  2. PoolSize 约等于并发 Redis 调用上限；打满后新请求等 PoolTimeout
  3. 以后接入 4.project 时，Connect Redis 会像 Connect MySQL 一样在启动时做一次

关键点
  - 【易错】在 Handler 里 NewClient 再 Close，等于每次请求握手，会打爆 Redis
  - 超时要设：网络抖动时宁可不走缓存，也不能把 HTTP 请求拖死
  - 本课单机；Failover / Cluster 客户端以后再说

对照：https://redis.uptrace.dev/guide/go-redis.html
第四章对照：4.project/internal/database/database.go（现在还没有 Redis，只学写法）
*/
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"go_learn/redis/internal/rdb"
)

func main() {
	ctx := context.Background()

	client := redis.NewClient(&redis.Options{
		Addr:         rdb.Addr(),
		PoolSize:     8,
		MinIdleConns: 1,
		DialTimeout:  3 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolTimeout:  4 * time.Second,
	})
	defer client.Close()

	if err := client.Ping(ctx).Err(); err != nil {
		fmt.Println("未连上 Redis，请先 docker compose up -d")
		fmt.Println(err)
		return
	}

	// 连发几次命令，让池里出现 Hits。
	key := rdb.Key("pool", "ping")
	for i := 0; i < 5; i++ {
		_ = client.Set(ctx, key, i, time.Minute).Err()
		_, _ = client.Get(ctx, key).Result()
	}

	s := client.PoolStats()
	fmt.Printf("PoolStats Hits=%d Misses=%d Timeouts=%d TotalConns=%d IdleConns=%d StaleConns=%d\n",
		s.Hits, s.Misses, s.Timeouts, s.TotalConns, s.IdleConns, s.StaleConns)
	fmt.Println("Hits 表示复用了池里的连接。以后在 4.project 里这个 Client 应放在进程级单例上。")
}

/*
运行：
  go run "04_客户端/01_Client与连接池.go"

预期：Ping 成功，Hits > 0。
小练习：对照 4.project/internal/database/database.go，设想 Redis 的 Connect 函数签名该长什么样。
*/
