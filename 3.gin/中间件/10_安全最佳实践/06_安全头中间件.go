// 官方标题：安全最佳实践（安全头中间件）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：把一组基础安全响应头封装为可复用中间件。
// 前置知识：了解 c.Header、c.Next 和安全头的基本用途。
// 易错点：示例 CSP 很严格，真实页面若加载 CDN、内联样式等资源，需要按最小权限原则调整。
//
// 官方讲解重述：安全头是简单而有效的加固步骤，分别降低点击劫持、MIME 嗅探、协议降级、
// XSS、敏感 URL 泄漏和浏览器设备 API 滥用等风险。
package main

import "github.com/gin-gonic/gin"

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Header("Content-Security-Policy", "default-src 'self'")
		c.Header("Referrer-Policy", "strict-origin")
		c.Header("Permissions-Policy", "geolocation=(), camera=(), microphone=()")
		c.Next()
	}
}

func main() { // 【为便于运行补充】官网只给中间件函数，这里补最小启动代码。
	r := gin.Default()
	r.Use(SecurityHeaders())
	r.GET("/", func(c *gin.Context) { c.JSON(200, gin.H{"message": "ok"}) })
	r.Run()
}

/*
测试：
  go run 06_安全头中间件.go
  curl -i http://localhost:8080/

预期：HTTP 200，并出现六个官方示例安全头。
常见失败：在纯 HTTP 开发环境测试 HSTS 效果；浏览器只在安全连接中接受 HSTS。
小练习：查阅 09_安全头，对比详细示例与此基础版本缺少哪些配置。
*/
