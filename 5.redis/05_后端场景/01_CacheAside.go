/*
本节：Cache-Aside（旁路缓存）

学什么
  读：先 Redis，miss 再查 DB，回写 Redis。写：先改 DB，再删（或改）缓存。
  本课用 map 模拟 MySQL，不接 4.project。

语法
  val, err := rdb.Get(ctx, key).Result()
  if errors.Is(err, redis.Nil) {
      val = db.Load(id)                 // 回源
      rdb.Set(ctx, key, val, ttl)
  }
  // 更新：
  db.Save(id, newVal)
  rdb.Del(ctx, key)                     // 删缓存，下次读再回填

掌握
  1. Redis 是副本，map/MySQL 是真相
  2. 更新常用「先 DB 再删缓存」，避免先改缓存再写 DB 失败导致脏缓存
  3. TTL 必须有：防止忘了删缓存时数据永远不更新

关键点
  - 【易错】只改 DB 不删缓存 → 用户看到旧文章
  - 缓存挂了应降级查 DB，不要把整个接口 500
  - 空值、热点失效见下一课三大问题

对照：https://redis.io/docs/latest/develop/clients/go/queryengine/  （缓存模式通识）
以后项目：4.project 第五阶段文章详情缓存
*/
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"go_learn/redis/internal/rdb"
)

// fakeDB 模拟 4.project 的 articles 表。
type fakeDB struct {
	mu   sync.Mutex
	rows map[int]string
}

func (d *fakeDB) Load(id int) (string, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	v, ok := d.rows[id]
	return v, ok
}

func (d *fakeDB) Save(id int, body string) {
	d.mu.Lock()
	d.rows[id] = body
	d.mu.Unlock()
}

func cacheKey(id int) string {
	return rdb.Key("aside", fmt.Sprintf("article:%d", id))
}

func getArticle(ctx context.Context, client *redis.Client, db *fakeDB, id int) (string, error) {
	key := cacheKey(id)
	val, err := client.Get(ctx, key).Result()
	if err == nil {
		fmt.Printf("  命中缓存 id=%d\n", id)
		return val, nil
	}
	if !errors.Is(err, redis.Nil) {
		fmt.Printf("  Redis 故障，降级 DB: %v\n", err)
	} else {
		fmt.Printf("  miss id=%d，回源 DB\n", id)
	}
	body, ok := db.Load(id)
	if !ok {
		return "", redis.Nil // 本课用 Nil 表示 DB 也没有；下一课会缓存空值
	}
	_ = client.Set(ctx, key, body, 2*time.Minute).Err()
	return body, nil
}

func updateArticle(ctx context.Context, client *redis.Client, db *fakeDB, id int, body string) {
	db.Save(id, body)          // 先改真相
	_ = client.Del(ctx, cacheKey(id)).Err() // 再删副本
	fmt.Printf("  已更新 DB 并 DEL %s\n", cacheKey(id))
}

func main() {
	ctx := context.Background()
	client, ok := rdb.TryConnect(ctx)
	if !ok {
		return
	}
	defer client.Close()
	rdb.FlushPrefix(ctx, client, rdb.Key("aside", ""))

	db := &fakeDB{rows: map[int]string{1: "第一版正文"}}

	fmt.Println("--- 第一次读：miss → DB → 回填 ---")
	body, _ := getArticle(ctx, client, db, 1)
	fmt.Println("  得到:", body)

	fmt.Println("--- 第二次读：应命中 ---")
	body, _ = getArticle(ctx, client, db, 1)
	fmt.Println("  得到:", body)

	fmt.Println("--- 更新标题：先 DB 再删缓存 ---")
	updateArticle(ctx, client, db, 1, "第二版正文")
	body, _ = getArticle(ctx, client, db, 1)
	fmt.Println("  更新后第一次读（miss 回源）:", body)
}

/*
运行：
  go run "05_后端场景/01_CacheAside.go"

预期：第一次 miss，第二次 hit，更新后再 miss 并读到第二版。
小练习：注释掉 Del 那一行，更新后再读，观察仍是第一版（脏缓存）。
*/
