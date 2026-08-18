/*
本节：Token 黑名单

学什么
  无状态 JWT 无法立刻作废。把 jti（或 token 哈希）写入 Redis，TTL = 该票剩余寿命。
  本课用字符串模拟 jti，不改 4.1JWT 代码。

语法
  SET blacklist:{jti} 1 EX <remaining seconds>
  GET blacklist:{jti}     有值 → 已登出/已踢，拒绝
  中间件：验签通过后先查黑名单，再放行

掌握
  1. key 用 jti 而不是整段 token：短、稳定，Claims 里要有 jti
  2. TTL 必须等于剩余寿命：票都过期了，黑名单留着只浪费内存
  3. Redis 挂了时「拒绝所有需吊销的请求」还是「放行」是产品决策——默认保守可拒绝刷新

关键点
  - 4.1JWT 现在没 jti、没黑名单，所以旧 Refresh 过期前仍能换票——这是那一课留下的坑
  - Access 很短时，往往只黑名单 Refresh；Access 等它自然过期
  - 踢人：把该用户所有未过期 Refresh 的 jti 都 SET 进黑名单（需要登录时记下 jti）

对照：../4.1JWT/README.md 第 6 课
以后项目：4.project 第五阶段 / 4.1JWT 升级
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

func blKey(jti string) string {
	return rdb.Key("bl", "jti:"+jti)
}

func revoke(ctx context.Context, client *redis.Client, jti string, remaining time.Duration) error {
	if remaining <= 0 {
		return nil // 票已过期，黑名单无意义
	}
	return client.Set(ctx, blKey(jti), "1", remaining).Err()
}

func isRevoked(ctx context.Context, client *redis.Client, jti string) (bool, error) {
	_, err := client.Get(ctx, blKey(jti)).Result()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func main() {
	ctx := context.Background()
	client, ok := rdb.TryConnect(ctx)
	if !ok {
		return
	}
	defer client.Close()
	rdb.FlushPrefix(ctx, client, rdb.Key("bl", ""))

	refreshJTI := "refresh-jti-demo-001"
	accessJTI := "access-jti-demo-001"

	fmt.Println("--- 登录后：两张票都有效 ---")
	rev, _ := isRevoked(ctx, client, refreshJTI)
	fmt.Printf("  Refresh 在黑名单? %v\n", rev)

	fmt.Println("--- 用户点登出：只拉黑 Refresh（Access 2h 内仍能用，这是短 Access 的取舍）---")
	_ = revoke(ctx, client, refreshJTI, 7*24*time.Hour)
	rev, _ = isRevoked(ctx, client, refreshJTI)
	acc, _ := isRevoked(ctx, client, accessJTI)
	fmt.Printf("  Refresh 吊销=%v  Access 吊销=%v\n", rev, acc)

	ttl, _ := client.TTL(ctx, blKey(refreshJTI)).Result()
	fmt.Printf("  黑名单 TTL≈%s （应对齐 Refresh 剩余寿命，不是随便 7 天）\n", ttl.Truncate(time.Hour))

	fmt.Println("--- 模拟短 TTL：2 秒后黑名单自己消失，旧票也已过期 ---")
	short := "refresh-jti-short"
	_ = revoke(ctx, client, short, 2*time.Second)
	time.Sleep(2200 * time.Millisecond)
	rev, _ = isRevoked(ctx, client, short)
	fmt.Printf("  过期后在黑名单? %v（票和名单一起没了）\n", rev)

	fmt.Println()
	fmt.Println("接入 4.1JWT 时要改三处：签发加 jti；logout 写 Redis；中间件/refresh 查 Redis。本课不动那份代码。")
}

/*
运行：
  go run "05_后端场景/05_Token黑名单.go"

预期：登出后 Refresh 在名单里；短 TTL 的 jti 2 秒后自动消失。
小练习：对照 4.1JWT/internal/auth/jwt.go 的 Claims，想 jti 字段该加在哪。
*/
