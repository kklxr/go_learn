/*
本节：什么时候不用 Redis

学什么
  Redis 很快，但不适合当万能数据库。选错会在「没法 JOIN、没法可靠事务、重启丢数据」上翻车。

语法
  （决策清单，对照本课跑过的命令）

掌握
  1. 权威数据、复杂查询、跨表一致性 → MySQL + GORM
  2. 热点读、TTL、计数、限流、锁、会话、短寿命黑名单 → Redis
  3. 两边都能做时：问「丢了怎么办」「要不要按字段查询」

关键点
  - 用 SCAN 冒充 WHERE，是把 Redis 当 MySQL 用的典型信号
  - 用 Redis 存用户密码、订单终态，是把副本当真相
  - 4.project 里 User/Article/Todo 仍然只在 MySQL；Redis 只加速或做辅助状态

对照：本课 01_入门/01_Redis是什么.go
*/
package main

import (
	"context"
	"fmt"

	"go_learn/redis/internal/rdb"
)

func main() {
	ctx := context.Background()
	client, ok := rdb.TryConnect(ctx)
	if !ok {
		return
	}
	defer client.Close()

	fmt.Println("用 Redis 硬查「所有 age>18 的用户」——没有索引，只能 SCAN + HGET，这是反例。")
	fmt.Println("下面写入 3 个 Hash，然后老老实实扫：体会为什么这活该交给 MySQL。")

	for i, age := range []int{17, 20, 22} {
		key := rdb.Key("anti", fmt.Sprintf("user:%d", i+1))
		_ = client.HSet(ctx, key, "name", fmt.Sprintf("u%d", i+1), "age", age).Err()
	}

	var cursor uint64
	var matched []string
	for {
		keys, next, err := client.Scan(ctx, cursor, rdb.Key("anti", "user:*"), 10).Result()
		if err != nil {
			fmt.Println(err)
			return
		}
		for _, k := range keys {
			age, _ := client.HGet(ctx, k, "age").Int()
			if age > 18 {
				matched = append(matched, k)
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	fmt.Printf("扫完全库才得到 age>18: %v\n", matched)
	fmt.Println()
	fmt.Println("留给 MySQL 的：用户、文章、待办、密码哈希、外键、分页列表。")
	fmt.Println("留给 Redis 的：文章详情缓存、登录限流、Refresh jti 黑名单、会话。")
	fmt.Println("学完清单后，不要急着改 4.1JWT——下一阶段才把这三招焊进项目。")
}

/*
运行：
  go run "06_运维概念/04_什么时候不用Redis.go"

预期：靠 SCAN 找出两个成年人 key，并打印分工。
小练习：写出 4.project 里「绝不能只放 Redis」的三张表名。
*/
