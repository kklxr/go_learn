/*
本节：手动设置安全头

学什么
  在中间件里校验 Host，并用 c.Header 写一组安全响应头。

语法
  r.Use(func(c *gin.Context) {
    if c.Request.Host != expectedHost {
      c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid host header"})
      return
    }
    c.Header("X-Frame-Options", "DENY")
    c.Next()
  })

掌握
  1. 匿名函数可以直接传给 Use
  2. Host 不匹配要 AbortWithStatusJSON，不要 Next
  3. Header 必须在写响应体之前设置

关键点
  - curl -I 发 HEAD，本例只注册 GET，会 404 但仍能看到这些头
  - 用 127.0.0.1 访问时 Host 对不上 localhost:8080，会 400

对照：https://gin-gonic.com/zh-cn/docs/middleware/security-headers/
*/
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	expectedHost := "localhost:8080"

	// 设置安全响应头。
	r.Use(func(c *gin.Context) {
		if c.Request.Host != expectedHost {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid host header"})
			return
		}

		c.Header("X-Frame-Options", "DENY")
		c.Header("Content-Security-Policy", "default-src 'self'; connect-src *; font-src *; script-src-elem * 'unsafe-inline'; img-src * data:; style-src * 'unsafe-inline';")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Header("Referrer-Policy", "strict-origin")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Permissions-Policy", "geolocation=(),midi=(),sync-xhr=(),microphone=(),camera=(),magnetometer=(),gyroscope=(),fullscreen=(self),payment=()")

		c.Next()
	})

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	r.Run() // 监听并服务于 0.0.0.0:8080。
}

/*
官方测试：
  go run 01_手动设置安全头.go
  # 检查响应头（-I 发送 HEAD，所以官网展示 404，但仍能看到中间件设置的头）
  curl localhost:8080/ping -I
  # 检查 Host Header 注入
  curl localhost:8080/ping -I -H "Host:neti.ee"

预期：第一次为 404 且包含 CSP、Permissions-Policy、HSTS、nosniff 等头；第二次为 400 JSON。
若要同时看到 GET 的 200 与响应头：curl -i http://localhost:8080/ping。
常见失败：通过 127.0.0.1 访问时 Host 是 127.0.0.1:8080，与 expectedHost 不同，会返回 400。
小练习：将允许的 Host 改为配置列表，并保持“默认拒绝”策略。
*/
