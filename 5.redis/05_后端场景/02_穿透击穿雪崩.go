/*
本节：穿透、击穿、雪崩

学什么
  缓存三件套问题：查不存在的数据、热点突然失效、大量 key 同时过期。各有一招。

语法
  穿透：缓存空值  SET id:999 "" EX 60   或布隆（本课不实现）
  击穿：热点失效时 SETNX 锁，只让一个请求回源，其它等
  雪崩：TTL 加抖动  ttl + rand(0, n)

掌握
  1. 穿透 = DB 没有的 id 被反复打；不缓存空值就会打穿到 DB
  2. 击穿 = 一个超热 key 过期，并发全部回源
  3. 雪崩 = 一批 key 同一秒过期，Redis 或 DB 被打满

关键点
  - 空值也要短 TTL，否则「刚创建的文章」会长时间被当成不存在
  - 抖动不要太大，否则热点提前过期；通常是 TTL 的 10% 量级
  - 单飞完整实现可用 golang.org/x/sync/singleflight；本课用 SETNX 示意

对照：缓存最佳实践（业界通识，Redis 官网 caching 模式）
*/
package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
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
	rdb.FlushPrefix(ctx, client, rdb.Key("cache3", ""))

	demoPenetration(ctx, client)
	demoStampedeLock(ctx, client)
	demoTTLJitter()
}

func demoPenetration(ctx context.Context, client *redis.Client) {
	fmt.Println("--- 穿透：不存在的 id=999 ---")
	key := rdb.Key("cache3", "article:999")
	loadNotExist := func() (string, bool) {
		fmt.Println("  回源 DB（没有这条）")
		return "", false
	}

	get := func() {
		val, err := client.Get(ctx, key).Result()
		if err == nil {
			if val == "" {
				fmt.Println("  命中空值缓存，不打 DB")
				return
			}
			fmt.Println("  命中", val)
			return
		}
		if !errors.Is(err, redis.Nil) {
			fmt.Println("  Redis 错", err)
			return
		}
		_, ok := loadNotExist()
		if !ok {
			// 【关键】缓存空字符串，短 TTL。下一请求走「命中空值」。
			_ = client.Set(ctx, key, "", 30*time.Second).Err()
		}
	}
	get()
	get()
}

func demoStampedeLock(ctx context.Context, client *redis.Client) {
	fmt.Println("--- 击穿：热点失效，SETNX 只让一个回源 ---")
	data := rdb.Key("cache3", "hot")
	lock := rdb.Key("cache3", "hot:lock")
	_ = client.Del(ctx, data).Err() // 模拟刚刚过期

	rebuild := func(who string) {
		ok, _ := client.SetNX(ctx, lock, who, 2*time.Second).Result()
		if !ok {
			fmt.Printf("  %s 没抢到锁，稍等后读缓存\n", who)
			time.Sleep(50 * time.Millisecond)
			val, _ := client.Get(ctx, data).Result()
			fmt.Printf("  %s 读到 %q\n", who, val)
			return
		}
		fmt.Printf("  %s 回源 DB 并回填\n", who)
		_ = client.Set(ctx, data, "hot-body", time.Minute).Err()
		_ = client.Del(ctx, lock).Err()
	}
	rebuild("请求A")
	rebuild("请求B")
}

func demoTTLJitter() {
	fmt.Println("--- 雪崩：TTL 加抖动 ---")
	base := 5 * time.Minute
	fmt.Println("  错误：一万篇文章都 SETEX 300，300 秒后一起失效")
	for i := 0; i < 3; i++ {
		jitter := time.Duration(rand.Intn(60)) * time.Second
		fmt.Printf("  文章 %d TTL = %s\n", i+1, (base + jitter).Truncate(time.Second))
	}
}

/*
运行：
  go run "05_后端场景/02_穿透击穿雪崩.go"

预期：第二次查 999 不再打印「回源 DB」；B 不回源；抖动 TTL 各不相同。
小练习：去掉空值 Set，连续 get() 两次，确认每次都打 DB。
*/
