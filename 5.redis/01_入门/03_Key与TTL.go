/*
本节：Key 与 TTL

学什么
  Key 是 Redis 的一等公民：命名、是否存在、过期时间，决定数据能不能被找到、何时消失。

语法
  SET key value EX 30          写入并 30 秒后过期
  GET key
  EXISTS key                   1=有 0=无
  TTL key                      查剩余过期时间；-1 永不过期；-2 不存在
  EXPIRE key 10                给已经存在的 key 追加过期时间
  PERSIST key                  删掉过期时间 → key 永久有效
  DEL key									     手动删除 key

  go-redis：
  rdb.Set(ctx, key, val, 30*time.Second)
  rdb.Exists(ctx, key).Val()
  rdb.TTL(ctx, key).Val()
  rdb.Expire(ctx, key, 10*time.Second)
  rdb.Del(ctx, key)


	Redis 并不是时间一到立刻从内存删掉数据
  惰性删除：有人GET访问这个 key 的时候，才检查是否过期，如果过期直接删掉，返回空
  定期删除：后台线程随机抽一批带过期的 key，主动清理
业务开发你只要记住：过期之后就读不到这个 key

掌握
  1. 命名用冒号分层：golearn:user:1:profile，方便 SCAN 按前缀清
  2. TTL 是缓存/验证码/黑名单的根基；没 TTL 的缓存会把内存吃满
  3. 过期后 GET 与从未写入一样，都是 redis.Nil

关键点
  - 【易错】TTL=-1 表示永久；TTL=-2 表示 key 不存在。不要只判断 err
  - 过期是惰性删除 + 定期抽样，不是到点立刻从内存抹掉，学习阶段当「过期后读不到」即可
  - 本课所有 key 带 golearn: 前缀，不 FLUSHDB，以免误删你本机其它数据

对照：https://redis.io/docs/latest/develop/use/keyspace/
命令：https://redis.io/docs/latest/commands/ttl/
*/
package main

import (
	"context"
	"errors"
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

	lesson := "keyttl"
	rdb.FlushPrefix(ctx, client, rdb.Key(lesson, ""))

	permanent := rdb.Key(lesson, "permanent")
	expiring := rdb.Key(lesson, "code")
	missing := rdb.Key(lesson, "never-written")

	// 永久 key：TTL=0 表示不设过期。学习可以玩，生产缓存不要这样。
	if err := client.Set(ctx, permanent, "forever", 0).Err(); err != nil {
		fmt.Println(err)
		return
	}
	// 验证码典型写法：值 + 短 TTL。
	if err := client.Set(ctx, expiring, "123456", 2*time.Second).Err(); err != nil {
		fmt.Println(err)
		return
	}

	printKey(ctx, client, "永久", permanent)
	printKey(ctx, client, "验证码", expiring)
	printKey(ctx, client, "从未写过", missing)

	n, _ := client.Exists(ctx, permanent, expiring, missing).Result()
	fmt.Printf("EXISTS 三个 key 中存在 %d 个\n", n)

	fmt.Println("等 2.2 秒，让验证码过期……")
	time.Sleep(2200 * time.Millisecond)
	printKey(ctx, client, "过期后的验证码", expiring)

	// EXPIRE 给永久 key 补上过期；PERSIST 再摘掉。
	okExp, _ := client.Expire(ctx, permanent, 60*time.Second).Result()
	ttl, _ := client.TTL(ctx, permanent).Result()
	fmt.Printf("EXPIRE 成功=%v  现在 TTL≈%s\n", okExp, ttl.Truncate(time.Second))
	client.Persist(ctx, permanent)
	ttl, _ = client.TTL(ctx, permanent).Result()
	fmt.Printf("PERSIST 之后 TTL=%s（-1ns 在 go-redis 里表示永不过期）\n", ttl)

	client.Del(ctx, permanent)
	printKey(ctx, client, "DEL 之后", permanent)
}

func printKey(ctx context.Context, client *redis.Client, label, key string) {
	val, err := client.Get(ctx, key).Result()
	ttl, _ := client.TTL(ctx, key).Result()
	switch {
	case errors.Is(err, redis.Nil):
		fmt.Printf("%s  %s  不存在  TTL=%s\n", label, key, ttl)
	case err != nil:
		fmt.Printf("%s  %s  错误: %v\n", label, key, err)
	default:
		fmt.Printf("%s  %s  = %q  TTL≈%s\n", label, key, val, ttl)
	}
}

/*
运行：
  go run "01_入门/03_Key与TTL.go"

预期：永久 key 能读；验证码 2 秒后变不存在；从未写入也是不存在。
redis-cli：TTL golearn:keyttl:code
小练习：把验证码 TTL 改成 60s，用 redis-cli 连续敲两次 TTL，看剩余秒数在减。
*/
