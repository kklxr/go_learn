// 官方标题：安全头（手动设置安全头）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/security-headers/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：用中间件设置常见浏览器安全响应头，并校验 Host 以降低 Host Header 注入风险。
// 前置知识：了解 HTTP 请求头、响应头以及浏览器同源安全概念。
// 易错点：curl -I 发送 HEAD，而示例只注册 GET，因此官网预期是 404，但安全头仍会出现；HSTS 只应在 HTTPS 下启用。
//
// 官方讲解重述：nosniff 防 MIME 嗅探；DENY 防 iframe 点击劫持；CSP 限制资源来源；
// HSTS 强制后续使用 HTTPS；Referrer-Policy 减少 URL 泄漏；Permissions-Policy 限制设备 API。
// X-XSS-Protection 已被现代浏览器基本弃用，仅用于旧浏览器纵深防御。
// 【新手理解】安全头是服务器给浏览器的一组“执行规则”，不是服务端业务鉴权的替代品。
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
