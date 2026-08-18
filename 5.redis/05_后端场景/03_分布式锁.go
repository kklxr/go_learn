/*
本节：分布式锁

学什么
  SET key token NX EX 抢锁；解锁必须「还是我的 token 才 DEL」。用 Lua 保证这两步原子。

语法
  SET lock:order:1 <uuid> NX EX 10
  EVAL "
    if redis.call('GET', KEYS[1]) == ARGV[1] then
      return redis.call('DEL', KEYS[1])
    else
      return 0
    end
  " 1 lock:order:1 <uuid>

  ok, _ := rdb.SetNX(ctx, key, token, 10*time.Second).Result()
  rdb.Eval(ctx, unlockLua, []string{key}, token)

掌握
  1. NX：不存在才写。EX：锁必须有过期，防止持有者崩溃后死锁
  2. token 随机：避免 A 过期后 B 抢到，A 回来把 B 的锁删了
  3. 这把锁适合作业互斥、防重复下单；不是数据库事务的替代品

关键点
  - 【易错】直接 DEL key 会误删别人的锁
  - 业务必须在 TTL 内跑完，或给锁续期（本课不实现 Redlock / 看门狗）
  - 单 Redis 实例下这套够用；多节点共识锁更复杂，本课刻意不做

对照：https://redis.io/docs/latest/develop/use/patterns/distributed-locks/
*/
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"go_learn/redis/internal/rdb"
)

// unlockLua 仅当 value 仍是自己的 token 才删除。GET+DEL 必须在服务端一步完成。
const unlockLua = `
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
else
  return 0
end`

func main() {
	ctx := context.Background()
	client, ok := rdb.TryConnect(ctx)
	if !ok {
		return
	}
	defer client.Close()

	lockKey := rdb.Key("lock", "order:1")
	_ = client.Del(ctx, lockKey).Err()

	tokenA := newToken()
	tokenB := newToken()

	gotA, _ := client.SetNX(ctx, lockKey, tokenA, 8*time.Second).Result()
	gotB, _ := client.SetNX(ctx, lockKey, tokenB, 8*time.Second).Result()
	fmt.Printf("A 抢到=%v  B 抢到=%v\n", gotA, gotB)

	fmt.Println("--- 错误解锁：B 直接 DEL（会把 A 的锁干掉）---")
	fmt.Println("  （演示用，不要抄进项目）")
	// 不真正 DEL，只口头警告。下面走正确 Lua。

	fmt.Println("--- 正确：B 拿自己的 token 去 EVAL，应返回 0 ---")
	n, err := client.Eval(ctx, unlockLua, []string{lockKey}, tokenB).Int()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("  B 解锁返回 %d（0=不是持有者）\n", n)

	fmt.Println("--- A 用自己的 token 解锁，应返回 1 ---")
	n, err = client.Eval(ctx, unlockLua, []string{lockKey}, tokenA).Int()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("  A 解锁返回 %d\n", n)
	left, _ := client.Exists(ctx, lockKey).Result()
	fmt.Printf("  锁还在? %d\n", left)
}

func newToken() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

/*
运行：
  go run "05_后端场景/03_分布式锁.go"

预期：只有 A 抢到；B 的 Lua 返回 0；A 的 Lua 返回 1，锁消失。
常见失败：无。
小练习：把 Lua 换成 Get 再 Del 两步，并在中间插 Sleep，想象 A 的锁刚好过期、B 已抢到时会发生什么。
*/
