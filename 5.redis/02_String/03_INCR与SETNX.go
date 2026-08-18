/*
本节：INCR 与 SETNX

学什么
  INCR：原子计数器，做访问量、限流
	SETNX：不存在才写入，分布式锁的基础

语法
  INCR key                 不存在则当 0 再 +1，返回新值
  INCRBY key n             一次性加 n
  SET key value NX EX 10   不存在才写，并带过期 —— 分布式锁的第一块砖
  GETDEL key               读完删除（一次性令牌）

  n, err := rdb.Incr(ctx, key).Result()
  ok, err := rdb.SetNX(ctx, key, token, 10*time.Second).Result()

掌握
  1. INCR 是原子的，不用 GET+SET，多 goroutine / 多实例也不会丢计数
  2. 固定窗口限流：INCR，若返回 1 则 EXPIRE（只在窗口起点设过期）
  3. SETNX 成功=抢到；失败=已有人占着。锁的完整版见 05_后端场景

关键点
  - 【易错】INCR 一个非数字 String 会报错；先 SET "abc" 再 INCR 必失败
  - 【易错】限流只 INCR 不 EXPIRE，计数器永存，窗口永远不会重置
  - SETNX 的值建议放随机 token，解锁时对 token 再删，避免误删别人的锁

对照：https://redis.io/docs/latest/commands/incr/
限流完整实现：05_后端场景/04_限流.go
*/
package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go_learn/redis/internal/rdb"
)

func main() {
	ctx := context.Background()
	client, ok := rdb.TryConnect(ctx)
	if !ok {
		return
	}
	defer client.Close()

	lesson := "incr"
	rdb.FlushPrefix(ctx, client, rdb.Key(lesson, ""))

	counter := rdb.Key(lesson, "pv")
	fmt.Println("--- 10 个 goroutine 同时 INCR，应得 10 ---")
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := client.Incr(ctx, counter).Result(); err != nil {
				fmt.Println("INCR", err)
			}
		}()
	}
	wg.Wait()
	n, _ := client.Get(ctx, counter).Int64()
	fmt.Printf("最终计数 = %d\n", n)

	fmt.Println("--- 固定窗口限流雏形：同一用户每 3 秒最多 2 次 ---")
	limitKey := rdb.Key(lesson, "login:alice")
	allow := func() bool {
		c, err := client.Incr(ctx, limitKey).Result()
		if err != nil {
			fmt.Println(err)
			return false
		}
		// 【关键】只有第一次（窗口刚打开）才设过期，否则每次请求都会把窗口推走。
		if c == 1 {
			_ = client.Expire(ctx, limitKey, 3*time.Second).Err()
		}
		return c <= 2
	}
	for i := 1; i <= 3; i++ {
		fmt.Printf("第 %d 次: 允许=%v\n", i, allow())
	}
	fmt.Println("等窗口过期……")
	time.Sleep(3200 * time.Millisecond)
	fmt.Printf("窗口过后: 允许=%v\n", allow())

	fmt.Println("--- SETNX 占坑 ---")
	lock := rdb.Key(lesson, "lock:order:1")
	got1, _ := client.SetNX(ctx, lock, "worker-A", 5*time.Second).Result()
	got2, _ := client.SetNX(ctx, lock, "worker-B", 5*time.Second).Result()
	holder, _ := client.Get(ctx, lock).Result()
	fmt.Printf("A 抢到=%v  B 抢到=%v  持有者=%q\n", got1, got2, holder)
}

/*
运行：
  go run "02_String/03_INCR与SETNX.go"

预期：并发 INCR=10；第 3 次登录被拒；3 秒后再放行；B 抢锁失败。
小练习：把 Expire 挪到 if c==1 外面（每次请求都 Expire），观察窗口是否还能卡住第 3 次。
*/
