/*
本节：Hash

学什么
  Hash = 一个 Redis Key，里面可以存放多个 field‑value (字段‑值) 键值对。改一个字段不必重写整包 JSON。

	对比 String (JSON 方案)
String：sess:abc 存一整块 JSON 字符串 {"uid":1,"username":"alice"}
修改login_count：先全部读出来 → 修改结构体 → 整体覆盖写回去
‑ Hash：只单独更新login_count，其他字段不动，不需要读取全部数据

语法
  HSET user:1 name alice age 20        	写入一个 / 多个字段
  HGET user:1 name                   	读取单个字段
  HGETALL user:1                    	读取所有字段
  HMGET user:1 name age               	读取多个字段
  HINCRBY user:1 age 1                	增加指定数值
  HEXISTS user:1 name                	检查字段是否存在
  HDEL user:1 age                    	删除字段

  rdb.HSet(ctx, key, "name", "alice", "age", 20)
  rdb.HGet(ctx, key, "name").Result()       // 缺字段 → redis.Nil
  rdb.HGetAll(ctx, key).Result()            // map[string]string
  rdb.HMGet(ctx, key, "name", "age")
  rdb.HIncrBy(ctx, key, "login_count", 1)

掌握
  1. 适合：会话、用户缓存里经常单字段更新
  2. 不适合：每次都整包读写（String+JSON 更简单）、字段特别多（HGETALL 会很大）
  3. Hash 的 TTL 在 key 上，不能给单个字段单独过期（Redis 8 有 HEXPIRE，本课当了解）

关键点
  - HGET 缺字段是 redis.Nil；HGETALL 缺 key 是空 map，err=nil
  - 对 Hash 用 GET/SET 会 WRONGTYPE
  - 对照 3.gin Redis 会话：cookie 只带 sid，数据就是 sess:{sid} 这份 Hash

对照：https://redis.io/docs/latest/develop/data-types/hashes/
Gin 会话：../3.gin/中间件/11_会话管理/02_基于Redis的会话.go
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

	lesson := "hash"
	rdb.FlushPrefix(ctx, client, rdb.Key(lesson, ""))

	sess := rdb.Key(lesson, "sess:abc")
	// 一次 HSET 多个字段，等价于给这个 sid 存一份会话。
	if err := client.HSet(ctx, sess,
		"uid", "1",
		"username", "alice",
		"login_count", 0,
	).Err(); err != nil {
		fmt.Println(err)
		return
	}
	// TTL 打在整个 Hash 上，不是某个字段。会话 30 分钟过期就是 Expire 这一个 key。
	_ = client.Expire(ctx, sess, 30*time.Minute).Err()
	_ = client.HIncrBy(ctx, sess, "login_count", 1).Err()

	name, err := client.HGet(ctx, sess, "username").Result()
	fmt.Printf("HGET username = %q err=%v\n", name, err)

	missing, err := client.HGet(ctx, sess, "email").Result()
	fmt.Printf("HGET 缺字段 email = %q  Nil=%v\n", missing, errors.Is(err, redis.Nil))

	all, _ := client.HGetAll(ctx, sess).Result()
	fmt.Printf("HGETALL = %#v\n", all)

	partial, _ := client.HMGet(ctx, sess, "uid", "email").Result()
	fmt.Printf("HMGet uid,email = %#v  （缺的是 nil）\n", partial)

	gone, _ := client.HGetAll(ctx, rdb.Key(lesson, "no-such")).Result()
	fmt.Printf("HGETALL 不存在的 key = %#v  len=%d  （不是错误）\n", gone, len(gone))

	fmt.Println("整包 JSON vs Hash：改 login_count 时，Hash 只动一个字段；String 要把整段 JSON GET-改-SET。")
}

/*
运行：
  go run "03_数据结构/01_Hash.go"

预期：username=alice；email 为 Nil；HGETALL 含 login_count=1。
小练习：学完后打开 3.gin 的 Redis 会话示例，指出 cookie 里有什么、Redis 里有什么。
*/
