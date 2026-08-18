/*
本节：单机就够了

学什么
  本课只碰单机 Redis。哨兵（自动故障转移）和集群（分片）是高可用/扩容，不是语法。

语法
  INFO replication
  ROLE
  单机：一个 redis-server，Client.Addr 指向它
  哨兵：Sentinel 盯着主从，主挂了切新主 —— go-redis 用 FailoverClient
  集群：数据按 slot 分到多节点 —— ClusterClient

掌握
  1. 学习、本地、小流量单实例足够；4.project 第五阶段也是单机
  2. 单机挂了：缓存可回源；黑名单/锁会短暂失能
  3. 先把命令和模式用熟，再看运维拓扑，否则被 Cluster 的 slot 劝退

关键点
  - 从库默认只读，别把写打到 replica
  - 分片后一次事务/Lua 不能跨 slot（key 要设计在同一 hash tag）
  - 「Redis 很高可用」常常是云厂商托管做的，不是 SET 命令自带的

对照：https://redis.io/docs/latest/operate/oss_and_stack/management/scaling/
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

	role, err := client.Do(ctx, "ROLE").Result()
	if err != nil {
		fmt.Println("ROLE", err)
		return
	}
	fmt.Printf("ROLE = %#v  （第一项应是 master）\n", role)

	info, _ := client.Info(ctx, "replication").Result()
	fmt.Println("INFO replication 摘录：")
	for _, line := range strings.Split(info, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "role:") ||
			strings.HasPrefix(line, "connected_slaves:") ||
			strings.HasPrefix(line, "master_replid:") {
			fmt.Println(" ", line)
		}
	}

	fmt.Println()
	fmt.Println("本课到此为止：一个容器、一个 Client、一份 key 设计。")
	fmt.Println("Sentinel / Cluster 等你真要上多机再学，避免现在把大脑花在运维拓扑上。")
}

/*
运行：
  go run "06_运维概念/03_单机就够了.go"

预期：role:master，connected_slaves:0。
小练习：无。知道「现在不用 Cluster」就算过关。
*/
