/*
本节：List

学什么
  List 是双向链表：两端推进弹出，适合队列和「最新 N 条」。

语法
  LPUSH key a b          左进（b 在最左）
  RPUSH key a b          右进
  LPOP / RPOP            两端弹出
  LRANGE key 0 -1        区间读取列表；0,-1代表取出全部元素；0 2 表示前 3 个
  LLEN key
  BLPOP key 5            阻塞最多 5 秒，空则超时返回 nil

  rdb.LPush / RPush / LPop / RPop
  rdb.LRange(ctx, key, 0, -1)
  rdb.BLPop(ctx, 2*time.Second, key)  // []string{key, value}

掌握
  1. 队列常用 LPUSH + RPOP（或反过来），两端反向就是栈
  2. BLPOP 没数据会等，适合 worker 取任务；超时不是故障
  3. LRANGE 0 -1 会把整个列表拉回内存，列表很长时不要这么干

关键点
  - Redis List 不是数组下标随机写的好手；改中间元素用 LSET，但随机插入很慢
  - 可靠消息队列生产多用 Stream；本课 List 只建立「队列」直觉
  - BLPOP 返回的是 key+value 两个元素的切片

对照：https://redis.io/docs/latest/develop/data-types/lists/
*/
package main

import (
	"context"
	"fmt"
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

	lesson := "list"
	rdb.FlushPrefix(ctx, client, rdb.Key(lesson, ""))

	q := rdb.Key(lesson, "queue:email")
	feed := rdb.Key(lesson, "feed:alice")

	fmt.Println("--- 队列：LPUSH 进，RPOP 出（FIFO）---")
	_ = client.LPush(ctx, q, "mail-1", "mail-2", "mail-3").Err()
	all, _ := client.LRange(ctx, q, 0, -1).Result()
	fmt.Printf("当前队列(左→右) = %v\n", all)
	for i := 0; i < 3; i++ {
		job, err := client.RPop(ctx, q).Result()
		fmt.Printf("RPOP → %q err=%v\n", job, err)
	}

	fmt.Println("--- 最新 3 条动态：LPUSH + LTRIM ---")
	for _, item := range []string{"发了文章", "点了赞", "关注了 bob", "评论了"} {
		_ = client.LPush(ctx, feed, item).Err()
		_ = client.LTrim(ctx, feed, 0, 2).Err() // 只留下标 0..2
	}
	latest, _ := client.LRange(ctx, feed, 0, -1).Result()
	fmt.Printf("最新 3 条 = %v\n", latest)

	fmt.Println("--- BLPOP 空队列，等 1 秒超时 ---")
	empty := rdb.Key(lesson, "empty-q")
	res, err := client.BLPop(ctx, time.Second, empty).Result()
	fmt.Printf("BLPOP 超时: res=%v err=%v  （go-redis 超时常见 redis: nil）\n", res, err)
}

/*
运行：
  go run "03_数据结构/02_List.go"

预期：mail 按 1、2、3 出队；feed 只剩最近 3 条；BLPOP 超时。
小练习：把 RPOP 改成 LPOP，观察出队顺序变成栈（LIFO）。
*/
