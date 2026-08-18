/*
本节：Pipeline

学什么
  Pipeline 把多条命令打包一次发出，降 RTT。TxPipeline 则再包一层 MULTI/EXEC。

语法
  pipe := rdb.Pipeline()
  c1 := pipe.Set(ctx, k1, "a", 0)
  c2 := pipe.Get(ctx, k1)
  _, err := pipe.Exec(ctx)
  val, err := c2.Result()   // Exec 之后才能 Result

  tx := rdb.TxPipeline()    // MULTI ... EXEC
  tx.Set(...)
  tx.Incr(...)
  _, err = tx.Exec(ctx)

掌握
  1. 连续无关的 GET/SET 优先 Pipeline，少打几次网络
  2. Redis 的 MULTI/EXEC 不是 MySQL 事务：中间失败不会自动回滚已成功的命令
  3. 真正的「如果仍是我的锁才删除」靠 Lua，见 05_分布式锁

关键点
  - 【易错】Exec 之前对 Cmd 调 Result，会一直等到超时或得到零值
  - Pipeline 不保证原子；TxPipeline 保证排队后一起执行，但仍无回滚
  - WATCH+EXEC 是乐观锁，本课不展开，锁那课用 SETNX+Lua 更常见

对照：https://redis.io/docs/latest/develop/use/pipelining/
go-redis：https://redis.uptrace.dev/guide/go-redis-pipelines.html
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

	lesson := "pipe"
	rdb.FlushPrefix(ctx, client, rdb.Key(lesson, ""))

	k1 := rdb.Key(lesson, "a")
	k2 := rdb.Key(lesson, "b")
	k3 := rdb.Key(lesson, "c")

	fmt.Println("--- 逐条：3 次网络往返 ---")
	t0 := time.Now()
	_ = client.Set(ctx, k1, "A", 0).Err()
	_ = client.Set(ctx, k2, "B", 0).Err()
	_ = client.Set(ctx, k3, "C", 0).Err()
	fmt.Printf("逐条 SET 耗时 %s（含 RTT，本机很快）\n", time.Since(t0))

	fmt.Println("--- Pipeline：打包一次发出 ---")
	t1 := time.Now()
	pipe := client.Pipeline()
	pipe.Set(ctx, k1, "A1", 0)
	pipe.Set(ctx, k2, "B1", 0)
	get := pipe.Get(ctx, k1)
	_, err := pipe.Exec(ctx)
	if err != nil {
		fmt.Println("Exec", err)
		return
	}
	val, _ := get.Result()
	fmt.Printf("Pipeline 耗时 %s  GET k1=%q\n", time.Since(t1), val)

	fmt.Println("--- TxPipeline：MULTI/EXEC 排队执行 ---")
	counter := rdb.Key(lesson, "n")
	tx := client.TxPipeline()
	tx.Set(ctx, counter, 0, 0)
	incr := tx.Incr(ctx, counter)
	_, _ = tx.Exec(ctx)
	n, _ := incr.Result()
	fmt.Printf("TxPipeline 后 INCR = %d\n", n)
	fmt.Println("记住：这里没有 ROLLBACK。条件更新请用 Lua 或 WATCH。")
}

/*
运行：
  go run "04_客户端/02_Pipeline.go"

预期：Pipeline 能读到打包进去的 GET；TxPipeline 后计数为 1。
小练习：把 get.Result() 挪到 Exec 之前，观察它如何卡住或失败。
*/
