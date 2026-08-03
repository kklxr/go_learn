// 官方标题：会话管理（基于 Redis 的会话）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/session-management/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：将会话数据存入 Redis，使多实例 Gin 服务共享同一会话状态。
// 前置知识：了解 Redis 地址、连接池和 cookie 仍用于保存会话标识。
// 易错点：运行前必须有 localhost:6379 Redis；生产密钥不能写死；Redis 故障会影响会话读写。
//
// 官方讲解重述：生产应用通常把会话放在共享 Redis 中，从而让负载均衡后的多个服务实例都能
// 读取相同状态。cookie 只携带标识，主要数据保存在服务端。
package main

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/redis"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// 连接 Redis 作为会话存储。
	store, err := redis.NewStore(10, "tcp", "localhost:6379", "", []byte("secret"))
	if err != nil {
		panic(err)
	}
	r.Use(sessions.Sessions("mysession", store))

	r.GET("/set", func(c *gin.Context) {
		session := sessions.Default(c)
		session.Set("count", 1)
		session.Save()
		c.JSON(http.StatusOK, gin.H{"count": 1})
	})

	r.GET("/get", func(c *gin.Context) {
		session := sessions.Default(c)
		count := session.Get("count")
		c.JSON(http.StatusOK, gin.H{"count": count})
	})

	r.Run(":8080")
}

/*
官方安装命令：go get github.com/gin-contrib/sessions
测试（先启动 Redis）：
  go run 02_基于Redis的会话.go
  curl -i -c redis-cookie.txt http://localhost:8080/set
  curl -i -b redis-cookie.txt http://localhost:8080/get

预期：/set 和 /get 都为 200，后者返回 {"count":1}。
常见失败：Redis 未启动时 NewStore/后续访问失败；忘记 -b 时 count 可能是 null。
小练习：启动两个不同端口的 Gin 实例并连接同一个 Redis，验证 cookie 可跨实例读取。
*/
