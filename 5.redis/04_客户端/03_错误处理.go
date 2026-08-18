/*
本节：错误处理

学什么
  把「没这个 key」、超时、类型错误、真故障分开。缓存未命中几乎总是正常路径。

语法
  val, err := rdb.Get(ctx, key).Result()
  if errors.Is(err, redis.Nil) { // 未命中
  }
  if err != nil { // 真错误：超时、网络、WRONGTYPE
  }

	ctx, cancel := context.WithTimeout(parent, 200*time.Millisecond)
	defer cancel()
	// 或：先 cancel() 再发命令，得到 context.Canceled

掌握
  1. redis.Nil = 业务上的 miss，通常回源 DB 或返回零值，不要打 error 日志当故障
  2. context 超时 / 网络错误 = 缓存层失败，请求应降级走 MySQL，而不是 500 整页挂
  3. WRONGTYPE：对 Hash 的 key 做 GET，说明 key 设计或结构选错了

关键点
  - 【易错】Get 的零值 "" 和 Nil 是两件事：SET key "" 之后 err=nil、val=""
  - errors.Is 才能穿过 wrap；不要 err == redis.Nil（有时能过，wrap 后不行）
  - 对照 GORM：redis.Nil ≈ gorm.ErrRecordNotFound，都不要和连接错误炖一锅

对照：https://redis.uptrace.dev/guide/go-redis.html#error-handling
GORM 对照：../3.gorm/05_进阶常用/06_错误处理.go
*/
package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"

	"go_learn/redis/internal/rdb"
)

func classify(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, redis.Nil):
		return "未命中 redis.Nil"
	case errors.Is(err, context.DeadlineExceeded):
		return "超时 DeadlineExceeded"
	case errors.Is(err, context.Canceled):
		return "已取消 Canceled"
	default:
		return "其它: " + err.Error()
	}
}

func main() {
	ctx := context.Background()
	client, ok := rdb.TryConnect(ctx)
	if !ok {
		return
	}
	defer client.Close()

	lesson := "err"
	rdb.FlushPrefix(ctx, client, rdb.Key(lesson, ""))

	miss := rdb.Key(lesson, "miss")
	empty := rdb.Key(lesson, "empty")
	hash := rdb.Key(lesson, "profile")

	_, err := client.Get(ctx, miss).Result()
	fmt.Printf("缺 key: %s\n", classify(err))

	_ = client.Set(ctx, empty, "", 0).Err()
	val, err := client.Get(ctx, empty).Result()
	fmt.Printf("空字符串: val=%q  %s\n", val, classify(err))

	_ = client.HSet(ctx, hash, "name", "alice").Err()
	_, err = client.Get(ctx, hash).Result() // WRONGTYPE
	fmt.Printf("对 Hash 用 GET: %s\n", classify(err))

	// 【关键】用已经取消的 context，避免「1ns 超时」在本机快到来不及触发。
	dead, cancel := context.WithCancel(ctx)
	cancel()
	_, err = client.Get(dead, empty).Result()
	fmt.Printf("已取消的 ctx: %s\n", classify(err))

	fmt.Println()
	fmt.Println("以后写 Cache-Aside：Nil → 查 MySQL；超时 → 也查 MySQL（降级）；WRONGTYPE → 修 key。")
}

/*
运行：
  go run "04_客户端/03_错误处理.go"

预期：四种情况打印不同分类。已取消的 ctx 应是超时或 Canceled。
小练习：把 classify 抄进自己的笔记，接入项目时缓存层只把「其它」打 error 日志。
*/
