/*
本节：Sorted Set（ZSet）

学什么
  ZSet 每个成员带一个 score，按分数排序。排行榜、延时任务都靠它。

语法
  ZADD rank 100 alice 80 bob
  ZINCRBY rank 5 alice
  ZRANGE rank 0 2 WITHSCORES          分数从低到高
  ZREVRANGE rank 0 2 WITHSCORES       从高到低（排行榜）
  ZRANK rank alice                    从 0 起的名次（低分在前）
  ZSCORE rank alice
  ZRANGEBYSCORE delay 0 1710000000    按分数范围取（延时队列：score=执行时间）
  ZREM rank alice

  rdb.ZAdd(ctx, key, redis.Z{Score: 100, Member: "alice"})
  rdb.ZRevRangeWithScores(ctx, key, 0, 2)
  rdb.ZRangeByScore(ctx, key, &redis.ZRangeBy{Min: "0", Max: fmt.Sprint(now)})

掌握
  1. member 唯一；重复 ZADD 同一 member 是更新分数
  2. 排行榜用 ZREVRANGE；延时任务用 score=unix 时间，定期 ZRANGEBYSCORE 捞到期的
  3. 滑动窗口限流也会用 ZSet：member 用唯一请求 id，score 用时间戳

关键点
  - ZRANGE 0 -1 同样会拉全量；排行榜一般只取 Top N
  - score 是 float64；时间用 Unix 秒或毫秒，同一套单位贯穿
  - 不要用 List 做排行榜再自己排序

对照：https://redis.io/docs/latest/develop/data-types/sorted-sets/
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
	client, ok := rdb.TryConnect(ctx)
	if !ok {
		return
	}
	defer client.Close()

	lesson := "zset"
	rdb.FlushPrefix(ctx, client, rdb.Key(lesson, ""))

	rank := rdb.Key(lesson, "article:likes")
	delay := rdb.Key(lesson, "delay:jobs")

	fmt.Println("--- 排行榜 ---")
	_ = client.ZAdd(ctx, rank,
		redis.Z{Score: 8, Member: "art-1"},
		redis.Z{Score: 20, Member: "art-2"},
		redis.Z{Score: 15, Member: "art-3"},
	).Err()
	_ = client.ZIncrBy(ctx, rank, 10, "art-1").Err() // art-1 变成 18
	top, _ := client.ZRevRangeWithScores(ctx, rank, 0, 2).Result()
	for i, z := range top {
		fmt.Printf("  #%d  %s  score=%.0f\n", i+1, z.Member, z.Score)
	}

	fmt.Println("--- 延时任务：score=到期 unix 秒 ---")
	now := time.Now().Unix()
	_ = client.ZAdd(ctx, delay,
		redis.Z{Score: float64(now - 5), Member: "already-due"},
		redis.Z{Score: float64(now + 3600), Member: "later"},
	).Err()
	due, _ := client.ZRangeByScore(ctx, delay, &redis.ZRangeBy{
		Min: "-inf",
		Max: fmt.Sprintf("%d", now),
	}).Result()
	fmt.Printf("已到期 = %v\n", due)
	if len(due) > 0 {
		_ = client.ZRem(ctx, delay, due[0]).Err() // 抢到后从集合摘掉，避免重复消费
		fmt.Println("已 ZREM already-due（真实 worker 还要配合锁，见 05 章）")
	}
}

/*
运行：
  go run "03_数据结构/04_ZSet.go"

预期：Top1 为 art-2(20)，然后 art-1(18)；already-due 被捞出。
小练习：ZADD 同一个 art-2 分数改成 3，观察它掉出榜首。
*/
