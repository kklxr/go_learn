// 官方标题：安全最佳实践（限流）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：使用 token bucket 按客户端 IP 限制请求速率。
// 前置知识：了解互斥锁、map 和 HTTP 429。
// 易错点：内存 map 会持续增长且只在单实例内有效；生产环境需清理过期客户端或使用 Redis 等分布式限流器。
//
// 官方讲解重述：限流用于抵御滥用、暴力攻击和资源耗尽。示例为每个 ClientIP 创建每秒 10 个
// 令牌、突发容量 20 的限流器，并用锁保护共享 map。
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
