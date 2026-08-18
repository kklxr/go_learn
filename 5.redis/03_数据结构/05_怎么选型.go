/*
本节：怎么选型

学什么
  同一份「用户资料」用四种结构都能存，差别在读写方式和能不能排序/去重。先问需求再选结构。

语法
  先问四件事：
    1. 每次整取还是改单个字段？
    2. 要不要去重 / 判断成员？
    3. 要不要按分数或时间排序？
    4. 要不要队列语义（两端进、阻塞取）？

掌握
  1. 默认先 String：缓存 JSON、验证码、计数、锁、黑名单
  2. 频繁改对象局部 → Hash；队列 → List；去重关系 → Set；排行/延时 → ZSet
  3. 选错结构往往还能「用」，但会多一次全量读写或在应用层自己排序

关键点
  - 没有万能结构。String 最简单，也最容易在「改一个字段」时写翻整包
  - Bitmap / HyperLogLog / Geo / Stream / JSON 本课刻意不做，需要时查官网
  - 选型表比背命令有用：二次复习只看本文件输出的对照

对照：https://redis.io/docs/latest/develop/data-types/
*/
package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"

	"go_learn/redis/internal/rdb"
)

type profile struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	ctx := context.Background()
	client, ok := rdb.TryConnect(ctx)
	if !ok {
		return
	}
	defer client.Close()

	lesson := "choose"
	rdb.FlushPrefix(ctx, client, rdb.Key(lesson, ""))

	p := profile{Name: "alice", Age: 20}

	fmt.Println("同一份资料四种写法（只演示存取，不是说四种都要用）")
	fmt.Println()

	// 1) String：整包 JSON。改 age 必须 GET → 改 → SET。
	sk := rdb.Key(lesson, "user:1:json")
	raw, _ := json.Marshal(p)
	_ = client.Set(ctx, sk, raw, 0).Err()
	got, _ := client.Get(ctx, sk).Bytes()
	fmt.Printf("String GET 整包 = %s\n", got)

	// 2) Hash：改 age 只 HSET 一个字段。
	hk := rdb.Key(lesson, "user:1:hash")
	_ = client.HSet(ctx, hk, "name", p.Name, "age", p.Age).Err()
	_ = client.HIncrBy(ctx, hk, "age", 1).Err()
	age, _ := client.HGet(ctx, hk, "age").Result()
	fmt.Printf("Hash 只改 age → %s\n", age)

	// 3) List：有序，可重复。适合时间线，不适合「资料」。
	lk := rdb.Key(lesson, "user:1:log")
	_ = client.LPush(ctx, lk, "login", "edit-profile", "login").Err()
	logs, _ := client.LRange(ctx, lk, 0, -1).Result()
	fmt.Printf("List 允许重复 = %v\n", logs)

	// 4) Set / ZSet：关系与排行，不是存资料正文的地方。
	zk := rdb.Key(lesson, "scoreboard")
	_ = client.ZAdd(ctx, zk, redis.Z{Score: 20, Member: "alice"}).Err()
	fmt.Println("ZSet 存的是 alice 的分数，不是 alice 的 name/email")

	fmt.Println()
	fmt.Println("决策捷径：")
	fmt.Println("  缓存 API 响应 / Token / 验证码     → String")
	fmt.Println("  会话、对象局部字段                  → Hash")
	fmt.Println("  队列、最新 N 条                     → List")
	fmt.Println("  点赞、关注、标签、去重               → Set")
	fmt.Println("  排行榜、延时任务、滑动窗口           → ZSet")
}

/*
运行：
  go run "03_数据结构/05_怎么选型.go"

预期：四种结构都能写，但语义不同。把终端「决策捷径」留下来二次复习。
小练习：给 4.project 的「文章详情缓存」和「登录限流」各选一种结构，写在纸上再对 05 章。
*/
