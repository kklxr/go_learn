/*
本节：内存与淘汰

学什么
  Redis 把数据放内存，内存是硬顶。缓存必须设 TTL；顶满后靠 maxmemory-policy 决定删谁。

语法
  INFO memory
  CONFIG GET maxmemory
  CONFIG GET maxmemory-policy
  MEMORY USAGE key          某个 key 大概占多少字节

掌握
  1. maxmemory=0 表示不限制——本机演示可以，生产必须设上限
  2. 缓存场景常用 allkeys-lru：不够了就扔最近最少用的
  3. 没 TTL 的 key 在 noeviction 下会让写入报 OOM，服务变只读失败

关键点
  - 黑名单、锁这类「必须在」的 key 也要 TTL，否则和缓存抢内存
  - LRU 不管业务优先级；真正不能丢的数据放 MySQL
  - MEMORY USAGE 是估算，用来建立「一条 JSON 缓存大概多大」的感觉

对照：https://redis.io/docs/latest/develop/reference/eviction/
*/
package main

import (
	"context"
	"fmt"
	"strings"

	"go_learn/redis/internal/rdb"
)

func main() {
	ctx := context.Background()
	client, ok := rdb.TryConnect(ctx)
	if !ok {
		return
	}
	defer client.Close()

	maxMem, _ := client.ConfigGet(ctx, "maxmemory").Result()
	policy, _ := client.ConfigGet(ctx, "maxmemory-policy").Result()
	fmt.Printf("maxmemory        = %#v  （0 = 不限制）\n", maxMem)
	fmt.Printf("maxmemory-policy = %#v\n", policy)

	info, _ := client.Info(ctx, "memory").Result()
	fmt.Println("INFO memory 摘录：")
	for _, line := range strings.Split(info, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "used_memory_human:") ||
			strings.HasPrefix(line, "maxmemory_human:") ||
			strings.HasPrefix(line, "mem_fragmentation_ratio:") {
			fmt.Println(" ", line)
		}
	}

	key := rdb.Key("mem", "sample")
	_ = client.Set(ctx, key, strings.Repeat("x", 1024), 0).Err()
	n, err := client.MemoryUsage(ctx, key).Result()
	if err != nil {
		fmt.Println("MEMORY USAGE", err)
		return
	}
	fmt.Printf("1KiB 字符串实际占用约 %d 字节（含过期、类型等元数据）\n", n)

	fmt.Println()
	fmt.Println("生产缓存建议：maxmemory 设上限 + allkeys-lru（或 allkeys-lfu）+ 每条都带 TTL。")
}

/*
运行：
  go run "06_运维概念/02_内存与淘汰.go"

预期：打印 used_memory_human 和一条 1KiB 值的 MEMORY USAGE。
小练习：把 1024 改成 10240，看占用是否近似线性增加。
*/
