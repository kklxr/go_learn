/*
本节：SCAN

学什么
  按前缀遍历 key。生产禁用 KEYS *：它会一次扫全库并阻塞 Redis。

语法
  SCAN cursor MATCH golearn:* COUNT 100
  （cursor 第一次传 0，返回 next；next=0 表示走完）

  var cursor uint64
  for {
      keys, cursor, err = rdb.Scan(ctx, cursor, "golearn:*", 100).Result()
      // 处理 keys
      if cursor == 0 { break }
  }
  iter := rdb.Scan(ctx, 0, "golearn:*", 100).Iterator()
  for iter.Next(ctx) { fmt.Println(iter.Val()) }

掌握
  1. SCAN 是游标，分批；KEYS 是一把梭，key 多时会卡死其它请求
  2. COUNT 是提示不是精确条数；MATCH 在服务端过滤
  3. 业务尽量靠「已知 key」点查（article:1），不要靠扫描做查询

关键点
  - Redis 不是 MySQL，没有 WHERE age>18 的二级索引（除非你自己用 ZSet 建）
  - 本课 FlushPrefix 已经在用 SCAN，生产清理也走 SCAN + DEL，或用带 TTL 自然过期
  - HSCAN / SSCAN / ZSCAN 用来扫某个 Hash/Set/ZSet 内部，不是扫 key 空间

对照：https://redis.io/docs/latest/commands/scan/
*/
package main

import (
	"context"
	"fmt"

	"go_learn/redis/internal/rdb"
)

func main() {
	ctx := context.Background()
	client, ok := rdb.TryConnect(ctx)
	if !ok {
		return
	}
	defer client.Close()

	lesson := "scan"
	rdb.FlushPrefix(ctx, client, rdb.Key(lesson, ""))

	for i := 1; i <= 5; i++ {
		_ = client.Set(ctx, rdb.Key(lesson, fmt.Sprintf("item:%d", i)), i, 0).Err()
	}
	_ = client.Set(ctx, rdb.Key("other", "x"), "not-in-scan", 0).Err()

	pattern := rdb.Key(lesson, "*")
	fmt.Printf("SCAN MATCH %s\n", pattern)

	var cursor uint64
	var found []string
	for {
		keys, next, err := client.Scan(ctx, cursor, pattern, 2).Result()
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("  cursor %d → %d  keys=%v\n", cursor, next, keys)
		found = append(found, keys...)
		cursor = next
		if cursor == 0 {
			break
		}
	}
	fmt.Printf("共 %d 个（不应包含 golearn:other:x）\n", len(found))

	fmt.Println("KEYS 也能列出，但本课不调用它。记住：命令存在 ≠ 生产能用。")
}

/*
运行：
  go run "04_客户端/04_Scan.go"

预期：分多轮扫出 5 个 item；other:x 不在结果里。COUNT=2 所以会看到多次 cursor。
小练习：把 COUNT 改成 100，观察轮数变少。
*/
