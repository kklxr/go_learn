/*
本节：限流

学什么
  自定义中间件按 c.ClientIP() 做令牌桶限流，超限 Abort。

语法
  ip := c.ClientIP()
  if !cl.limiter.Allow() {
    c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
    return
  }
  c.Next()
  r.Use(RateLimiter())

掌握
  1. RateLimiter 返回 gin.HandlerFunc，用 Use 全局挂
  2. 超限用 AbortWithStatusJSON(429)，不要 Next
  3. ClientIP 的结果受 SetTrustedProxies 影响

关键点
  - 超限必须 Abort，否则后续处理函数仍会跑
  - 未配可信代理时不要把 X-Forwarded-For 当真实 IP

对照：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
*/
package main

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

func RateLimiter() gin.HandlerFunc {
	type client struct {
		limiter *rate.Limiter
	}

	var (
		mu      sync.Mutex
		clients = make(map[string]*client)
	)

	return func(c *gin.Context) {
		ip := c.ClientIP()

		mu.Lock()
		if _, exists := clients[ip]; !exists {
			// 每秒允许 10 个请求，突发容量为 20。
			clients[ip] = &client{limiter: rate.NewLimiter(10, 20)}
		}
		cl := clients[ip]
		mu.Unlock()

		if !cl.limiter.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			return
		}

		c.Next()
	}
}

func main() {
	r := gin.Default()
	r.Use(RateLimiter())
	r.GET("/api/resource", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})
	r.Run()
}

/*
测试（官网未给 curl，按官方路由补充）：
  go run 03_限流.go
  1..30 | ForEach-Object { curl.exe -s -o NUL -w "%{http_code}`n" http://localhost:8080/api/resource }

预期：快速突发请求中先出现 200，令牌耗尽后出现 429；稍等后令牌会逐步补充。
常见失败：错误信任 X-Forwarded-For 会让攻击者伪造 IP 绕过限流，应正确配置 TrustedProxies。
小练习：把速率改为每秒 1 个、突发 2 个，更直观地观察 429。
*/
