/*
本节：基于 Redis 的会话

学什么
  用 redis.NewStore 替换 cookie store，读写 API 仍是 Set/Get/Save。

语法
  store, err := redis.NewStore(10, "tcp", "localhost:6379", "", []byte("secret"))
  r.Use(sessions.Sessions("mysession", store))
  session := sessions.Default(c)
  session.Set("count", 1)
  session.Save()
  count := session.Get("count")

掌握
  1. NewStore 参数：连接池大小、网络、地址、密码、密钥
  2. 挂上后读写 API 与 cookie 会话相同
  3. cookie 只带会话 ID，数据在 Redis

关键点
  - NewStore 失败要处理 err，Redis 没起来会 panic
  - 请求不带回 cookie 时 Get 得到 nil

对照：https://gin-gonic.com/zh-cn/docs/middleware/session-management/
*/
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
