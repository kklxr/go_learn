/*
本节：安全头中间件

学什么
  把一组 c.Header 封装成 gin.HandlerFunc，用 Use 全局挂上。

语法
  func SecurityHeaders() gin.HandlerFunc {
    return func(c *gin.Context) {
      c.Header("X-Frame-Options", "DENY")
      c.Header("X-Content-Type-Options", "nosniff")
      c.Next()
    }
  }
  r.Use(SecurityHeaders())

掌握
  1. 中间件工厂返回 HandlerFunc，便于复用
  2. 先写头再 Next，保证下游响应带上这些头
  3. 本例挂了六个官方示例头

关键点
  - Header 写在 Next 之后，可能赶不上已写出的响应
  - 示例 CSP 是 default-src 'self'，页面有外链时要改

对照：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
*/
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
