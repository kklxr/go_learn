/*
本节：Set

学什么
  Set 是无序、去重的集合。适合「有没有点过赞」「共同关注」。

语法
  SADD key m1 m2
  SREM key m1
  SISMEMBER key m1        1=在 0=不在
  SMEMBERS key            全量（成员多时慎用）
  SCARD key               基数
  SINTER a b              交集
  SUNION a b
  SDIFF a b

  rdb.SAdd / SRem / SIsMember / SMembers / SCard
  rdb.SInter(ctx, ka, kb)

掌握
  1. 同一 member 加两次，集合里仍一份
  2. 判断存在用 SISMEMBER，不要 SMEMBERS 再自己循环
  3. 交并差是 Set 相对 Hash/String 的独特能力

关键点
  - SMEMBERS 会把整个集合拉回来；超大集合用 SSCAN
  - 成员是字符串；uid 用 strconv，不要把结构体当 member
  - 「点赞数」用 SCARD；「是否已赞」用 SISMEMBER——不要只用 String 计数而无法判断重复点

对照：https://redis.io/docs/latest/develop/data-types/sets/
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

	lesson := "set"
	rdb.FlushPrefix(ctx, client, rdb.Key(lesson, ""))

	liked := rdb.Key(lesson, "article:1:liked")
	alice := rdb.Key(lesson, "user:alice:following")
	bob := rdb.Key(lesson, "user:bob:following")

	fmt.Println("--- 点赞：去重 + 是否已赞 + 人数 ---")
	_ = client.SAdd(ctx, liked, "alice", "bob", "alice").Err() // alice 重复，只算一次
	n, _ := client.SCard(ctx, liked).Result()
	yes, _ := client.SIsMember(ctx, liked, "alice").Result()
	no, _ := client.SIsMember(ctx, liked, "carol").Result()
	fmt.Printf("点赞数=%d  alice已赞=%v  carol已赞=%v\n", n, yes, no)

	fmt.Println("--- 共同关注：SINTER ---")
	_ = client.SAdd(ctx, alice, "go", "redis", "gin").Err()
	_ = client.SAdd(ctx, bob, "redis", "mysql", "gin").Err()
	common, _ := client.SInter(ctx, alice, bob).Result()
	onlyAlice, _ := client.SDiff(ctx, alice, bob).Result()
	fmt.Printf("共同=%v  仅 alice=%v\n", common, onlyAlice)
}

/*
运行：
  go run "03_数据结构/03_Set.go"

预期：点赞数 2；carol 未赞；共同含 redis 与 gin。
小练习：SREM alice 后再 SISMEMBER，确认可变回未赞。
*/
