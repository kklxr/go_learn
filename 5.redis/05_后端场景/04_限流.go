/*
本节：限流

学什么
  固定窗口：INCR + 仅首次 EXPIRE。滑动窗口：ZSet 按时间戳记每次请求。

语法
  固定窗口（每 60s 最多 N 次）：
    c = INCR login:alice
    if c == 1 { EXPIRE login:alice 60 }
    allow = c <= N

  滑动窗口：
    ZREMRANGEBYSCORE k 0 now-window
    ZADD k now uuid
    ZCARD k
    EXPIRE k window
    allow = card <= N

掌握
  1. 登录接口防刷：先限流再验密码，避免 bcrypt 被打满 CPU
  2. 固定窗口实现简单，窗口边界可能「两秒内 2N 次」
  3. 滑动更平滑，代码稍长；学习阶段固定窗口通常够用

关键点
  - 【易错】每次请求都 EXPIRE，窗口会跟着请求走，限流失效
  - key 带用户或 IP：login:ip:1.2.3.4 或 login:user:alice
  - 限流失败应返回 429，不要 500

对照：4.1JWT 刻意不做登录限流；以后第五阶段再接入项目
*/
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"go_learn/redis/internal/rdb"
)

func allowFixed(ctx context.Context, client *redis.Client, key string, n int64, window time.Duration) (int64, bool) {
	c, err := client.Incr(ctx, key).Result()
	if err != nil {
		return 0, false
	}
	if c == 1 {
		_ = client.Expire(ctx, key, window).Err()
	}
	return c, c <= n
}

func allowSliding(ctx context.Context, client *redis.Client, key string, n int64, window time.Duration) (int64, bool) {
	now := float64(time.Now().UnixMilli())
	min := now - float64(window.Milliseconds())
	pipe := client.TxPipeline()
	pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%f", min))
	pipe.ZAdd(ctx, key, redis.Z{Score: now, Member: newMember()})
	card := pipe.ZCard(ctx, key)
	pipe.Expire(ctx, key, window)
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, false
	}
	c, _ := card.Result()
	return c, c <= n
}

func main() {
	ctx := context.Background()
	client, ok := rdb.TryConnect(ctx)
	if !ok {
		return
	}
	defer client.Close()
	rdb.FlushPrefix(ctx, client, rdb.Key("rl", ""))

	fmt.Println("--- 固定窗口：3 秒内最多 2 次 ---")
	fk := rdb.Key("rl", "login:alice")
	for i := 1; i <= 3; i++ {
		c, ok := allowFixed(ctx, client, fk, 2, 3*time.Second)
		fmt.Printf("  第 %d 次 count=%d 允许=%v\n", i, c, ok)
	}

	fmt.Println("--- 滑动窗口：1 秒内最多 2 次 ---")
	sk := rdb.Key("rl", "slide:alice")
	for i := 1; i <= 3; i++ {
		c, ok := allowSliding(ctx, client, sk, 2, time.Second)
		fmt.Printf("  第 %d 次 card=%d 允许=%v\n", i, c, ok)
	}
	fmt.Println("等 1.1 秒让窗口滑过去……")
	time.Sleep(1100 * time.Millisecond)
	c, ok2 := allowSliding(ctx, client, sk, 2, time.Second)
	fmt.Printf("  窗口外 count=%d 允许=%v\n", c, ok2)
}

func newMember() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

/*
运行：
  go run "05_后端场景/04_限流.go"

预期：两种算法第 3 次都拒绝；滑动窗口睡完后再允许。
小练习：连续快速跑固定窗口 2 次，在窗口即将结束时再跑 2 次，体会「边界突发」。
*/
