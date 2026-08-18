/*
本节：GET / SET

学什么
  String 是用得最多的结构：一段值对应一个 key。缓存 JSON、验证码、开关都走它。

语法
  SET key value
  GET key
  MSET k1 v1 k2 v2
  MGET k1 k2
  SET key value NX        仅当 key 不存在才写
  SET key value XX        仅当 key 已存在才写

  rdb.Set(ctx, key, val, 0)
  rdb.Get(ctx, key).Result()          // (string, error)
  rdb.MSet(ctx, "k1", "v1", "k2", "v2")  批量一次性写入多个 key-value
  rdb.MGet(ctx, "k1", "k2").Result()  // []any   一次性读取多个 key
  rdb.SetNX(ctx, key, val, ttl)     key 不存在才写入，存在直接失败
  rdb.SetXX(ctx, key, val, ttl)     key 存在才写入，不存在直接失败

掌握
  1. 缺 key：Get 返回 redis.Nil，不是 ""，也不是普通 error
  2. 空字符串是合法值：SET key "" 之后 GET 得到 ""，err=nil
  3. MGET 一次网络往返拿多个 key，适合拼页面热点

关键点
  - 【易错】if err != nil { return err } 会把「缓存未命中」当成故障。必须 errors.Is(err, redis.Nil)
  - GET 只用于 String；对 Hash 用 GET 会 WRONGTYPE
  - 值在 Redis 里都是字节；Go 里常用 string，JSON 就 Set 那段 JSON 文本

对照：https://redis.io/docs/latest/develop/data-types/strings/
*/
package main

import (
	"context"
	"encoding/json"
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

	lesson := "getset"
	rdb.FlushPrefix(ctx, client, rdb.Key(lesson, ""))

	title := rdb.Key(lesson, "article:1:title")
	missing := rdb.Key(lesson, "article:9:title")
	empty := rdb.Key(lesson, "empty")

	_ = client.Set(ctx, title, "Hello Redis", 0).Err()
	_ = client.Set(ctx, empty, "", 0).Err()

	mustGet := func(key string) {
		val, err := client.Get(ctx, key).Result()
		switch {
		case errors.Is(err, redis.Nil):
			fmt.Printf("GET %s → 未命中（redis.Nil）\n", key)
		case err != nil:
			fmt.Printf("GET %s → 故障 %v\n", key, err)
		default:
			fmt.Printf("GET %s → %q\n", key, val)
		}
	}
	mustGet(title)
	mustGet(missing)
	mustGet(empty) // 【易错】空字符串命中了，不是 Nil

	// 缓存一篇「文章」：业务里通常 json.Marshal 后整包 Set。
	type article struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
	}
	raw, _ := json.Marshal(article{ID: 1, Title: "Hello Redis"})
	jsonKey := rdb.Key(lesson, "article:1")
	_ = client.Set(ctx, jsonKey, raw, 5*time.Minute).Err()
	got, _ := client.Get(ctx, jsonKey).Bytes()
	var a article
	_ = json.Unmarshal(got, &a)
	fmt.Printf("JSON 缓存读回: %+v\n", a)

	k1 := rdb.Key(lesson, "a")
	k2 := rdb.Key(lesson, "b")
	_ = client.MSet(ctx, k1, "A", k2, "B").Err()
	vals, _ := client.MGet(ctx, k1, k2, missing).Result()
	fmt.Printf("MGET → %#v  （缺的那个是 nil，不是错误）\n", vals)

	nxKey := rdb.Key(lesson, "once")
	first, _ := client.SetNX(ctx, nxKey, "first", 0).Result()
	second, _ := client.SetNX(ctx, nxKey, "second", 0).Result()
	fmt.Printf("SETNX 第一次=%v 第二次=%v（第二次应 false，值仍是 first）\n", first, second)
	val, _ := client.Get(ctx, nxKey).Result()
	fmt.Printf("当前值 = %q\n", val)
}

/*
运行：
  go run "02_String/01_GET_SET.go"

预期：未命中打印 redis.Nil；空字符串能读回；SETNX 第二次失败。
小练习：对 jsonKey 执行 GET，把 JSON 拷出来，对照 4.project 的 Article 结构想想缓存整包的代价（改一个字段也要重写整段）。
*/
