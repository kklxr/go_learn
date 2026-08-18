/*
本节：过期

学什么
  String 的写入经常和过期绑在一起。SET 的默认行为会清掉旧 TTL，这是最常见的坑。

语法
  SET key value EX 30          写入并覆盖 TTL 为 30s
  SET key value KEEPTTL        改值但保留原来的剩余 TTL
  SETEX key 30 value           老写法，等价 SET EX
  GETEX key EX 30              读的同时刷新 TTL（滑动过期）

  rdb.Set(ctx, key, val, 30*time.Second)
  rdb.SetArgs(ctx, key, val, redis.SetArgs{KeepTTL: true})  只修改值，保留原来剩下的过期时间
  rdb.GetEx(ctx, key, 30*time.Second)  读的同时刷新 TTL（滑动过期）

掌握
  1. Set(ctx, key, val, 0) 会变成永久 key，连原来的过期也拆掉
  2. 要改值又保过期：KeepTTL，或每次都带上完整 TTL
  3. 会话滑动过期用 GETEX / EXPIRE 重置，而不是「读完再 SET」

关键点
  - 【易错】「先 GET 再 SET 回去」会把 TTL 清成永久，除非你显式再 EXPIRE
  - 黑名单 TTL 必须等于 Token 剩余寿命：过早删会复活旧票，过晚浪费内存
  - 0 在 go-redis 的 Set 里表示「不设过期」，不是 0 秒过期

对照：https://redis.io/docs/latest/commands/set/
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

	lesson := "expire"
	rdb.FlushPrefix(ctx, client, rdb.Key(lesson, ""))

	wiped := rdb.Key(lesson, "wiped")
	kept := rdb.Key(lesson, "kept")
	slid := rdb.Key(lesson, "session")

	_ = client.Set(ctx, wiped, "v1", 10*time.Second).Err()
	_ = client.Set(ctx, kept, "v1", 10*time.Second).Err()
	_ = client.Set(ctx, slid, "sid-1", 3*time.Second).Err()

	fmt.Println("--- 错误示范：SET 不带 TTL，旧过期被清掉 ---")
	printTTL(ctx, client, "改值前", wiped)
	_ = client.Set(ctx, wiped, "v2", 0).Err() // 【易错】0 = 永久
	printTTL(ctx, client, "SET 不带过期后", wiped)

	fmt.Println("--- KeepTTL：改值，剩余寿命不动 ---")
	printTTL(ctx, client, "改值前", kept)
	_ = client.SetArgs(ctx, kept, "v2", redis.SetArgs{KeepTTL: true}).Err()
	printTTL(ctx, client, "KeepTTL 后", kept)

	fmt.Println("--- GETEX：读一次，TTL 重新变成 3s（滑动会话）---")
	printTTL(ctx, client, "读前", slid)
	time.Sleep(1200 * time.Millisecond)
	printTTL(ctx, client, "睡 1.2s 后", slid)
	_, _ = client.GetEx(ctx, slid, 3*time.Second).Result()
	printTTL(ctx, client, "GETEX 刷新后", slid)
}

func printTTL(ctx context.Context, client *redis.Client, label, key string) {
	val, err := client.Get(ctx, key).Result()
	ttl, _ := client.TTL(ctx, key).Result()
	if err != nil {
		fmt.Printf("%s  %s  err=%v TTL=%s\n", label, key, err, ttl)
		return
	}
	// go-redis 把 Redis 的 TTL=-1（永久）映射成 -1ns；Truncate 成毫秒会变成 0s，容易误读。
	ttlText := ttl.String()
	if ttl < 0 {
		ttlText = "永久(-1)"
	} else {
		ttlText = ttl.Truncate(time.Millisecond).String()
	}
	fmt.Printf("%s  val=%q  TTL≈%s\n", label, val, ttlText)
}

/*
运行：
  go run "02_String/02_过期.go"

预期：第一条 TTL 变成永久(-1)；KeepTTL 仍约 10s；GETEX 后 TTL 回到约 3s。
小练习：用 redis-cli 对 wiped 执行 TTL，确认是 -1，再 EXPIRE 回去。
*/
