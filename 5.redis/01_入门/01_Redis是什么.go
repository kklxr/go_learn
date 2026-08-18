/*
本节：Redis 是什么

学什么
  建立心智：Redis 是内存数据结构服务器，不是「更快的 MySQL」，也不是只能做缓存。

语法
  （本课先建立分工，命令从下一课开始敲）
  MySQL：用户 / 文章 / 待办 —— 权威数据、事务、复杂查询
  Redis：热数据、TTL、计数、会话、锁、限流 —— 副本或临时状态

掌握
  1. 五种经典结构：String / Hash / List / Set / Sorted Set
  2. Key 会过期；进程重启是否丢数据取决于持久化（本课 compose 默认丢）
  3. 和 4.1JWT 的关系：无状态 JWT 要立刻作废，必须另存黑名单——那是 Redis 的活，本课先不接项目

关键点
  - 缓存永远是副本，MySQL 才是真相（Token 黑名单除外，吊销能力依赖 Redis 在线）
  - 不要把 Redis 当主库：没有 MySQL 那种多表 JOIN / 外键 / 回滚事务
  - 本文件连不上 Redis 也会把心智打印完，方便先读再起容器

对照：https://redis.io/docs/latest/develop/get-started/
后续项目：4.project 第五阶段（热点缓存、限流、Token 黑名单）
*/
package main

import (
	"context"
	"fmt"
	"time"

	"go_learn/redis/internal/rdb"
)

func main() {
	fmt.Println("========== Redis vs MySQL 分工 ==========")
	fmt.Println("MySQL 管「是什么」（alice 的文章正文、用户密码哈希）")
	fmt.Println("Redis 管「此刻怎样」（这篇热文的缓存、这一分钟登录了几次、这张票作不作废）")
	fmt.Println()
	fmt.Println("五种结构（后面每一种单独一课）：")
	fmt.Println("  String      一段值：缓存 JSON、验证码、计数器")
	fmt.Println("  Hash        字段 map：会话、用户资料局部更新")
	fmt.Println("  List        链表：队列、最新 N 条")
	fmt.Println("  Set         无序去重：点赞集合、标签")
	fmt.Println("  Sorted Set  带分数：排行榜、延时任务")
	fmt.Println()
	fmt.Println("本课 compose 关掉了 RDB/AOF：容器一重启，数据没了。这是刻意的，别当生产配置。")
	fmt.Println()

	ctx := context.Background()
	client, ok := rdb.TryConnect(ctx)
	if !ok {
		fmt.Println("（容器起来后再跑一次，可以看到下面的 SET/GET 演示）")
		return
	}
	defer client.Close()

	// 用一个 String 证明：连上的是「按 key 存值」的服务器，不是表。
	key := rdb.Key("intro", "hello")
	if err := client.Set(ctx, key, "world", 30*time.Second).Err(); err != nil {
		fmt.Printf("SET 失败: %v\n", err)
		return
	}
	val, err := client.Get(ctx, key).Result()
	if err != nil {
		fmt.Printf("GET 失败: %v\n", err)
		return
	}
	ttl, _ := client.TTL(ctx, key).Result()
	fmt.Printf("试写成功  %s = %q  TTL≈%s\n", key, val, ttl.Truncate(time.Second))
	fmt.Println("redis-cli 对照：")
	fmt.Println("  docker exec -it golearn-redis redis-cli")
	fmt.Println("  GET golearn:intro:hello")
	fmt.Println("  TTL golearn:intro:hello")
}

/*
运行：
  cd 5.redis
  docker compose up -d          # 第一次需要
  go run "01_入门/01_Redis是什么.go"

预期：打印分工说明；已启动时再打印 SET/GET 结果。
未启动：只打印心智 + 启动命令，退出码 0。
小练习：用 redis-cli 读同一个 key，确认和终端输出一致。
*/
