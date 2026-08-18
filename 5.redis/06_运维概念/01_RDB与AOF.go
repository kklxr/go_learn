/*
本节：RDB 与 AOF

学什么
  Redis 默认在内存里。要重启不丢，靠快照（RDB）或逐条日志（AOF）。本课 compose 两个都关了。

语法
  INFO persistence
  CONFIG GET save
  CONFIG GET appendonly
  LASTSAVE
  BGSAVE                 后台拍快照（学习环境 save 已关掉，命令仍可手动触发）

掌握
  1. RDB：某一时刻的照片，丢上次快照之后的写入；恢复快
  2. AOF：近似每条写命令追加；更不容易丢，文件更大、重启回放更慢
  3. 缓存可以丢；黑名单/队列若当真相，必须开持久化或接受重启后能力消失

关键点
  - 本课 docker-compose `--save "" --appendonly no`：容器重启 = 空库，这是刻意的
  - 生产缓存集群常用 RDB 或「重启即回源 DB」；会话/黑名单要想清楚丢了会怎样
  - AOF 还有 everysec / always / no 三种 fsync，细节本课点到为止

对照：https://redis.io/docs/latest/operate/oss_and_stack/management/persistence/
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

	save, _ := client.ConfigGet(ctx, "save").Result()
	aof, _ := client.ConfigGet(ctx, "appendonly").Result()
	fmt.Printf("CONFIG save      = %#v  （空字符串 = 本课关掉了定时 RDB）\n", save)
	fmt.Printf("CONFIG appendonly = %#v  （no = 关掉 AOF）\n", aof)

	info, err := client.Info(ctx, "persistence").Result()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("INFO persistence 摘录：")
	for _, line := range strings.Split(info, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "rdb_") || strings.HasPrefix(line, "aof_") || strings.HasPrefix(line, "loading:") {
			fmt.Println(" ", line)
		}
	}

	fmt.Println()
	fmt.Println("对照：MySQL 提交成功一般落盘；Redis 在本课配置下进程一死，SET 过的全没。")
	fmt.Println("所以 Cache-Aside 才能成立——丢了就回源。黑名单丢了 = 已登出的票复活。")
}

/*
运行：
  go run "06_运维概念/01_RDB与AOF.go"

预期：save 为空或空字符串，appendonly=no。
小练习：docker compose 里改成 --appendonly yes，重启后再跑，看 appendonly 变成 yes。改完请改回去，以免和「学习环境可丢」的设定打架。
*/
