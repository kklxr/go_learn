// 官方标题：安全最佳实践（XSS 防护）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：正确返回不可信输入，理解 JSON Content-Type、SecureJSON 与 nosniff 的作用。
// 前置知识：了解 XSS、HTML 转义、JSON 和响应 Content-Type。
// 易错点：不要用 c.String 返回结构化用户数据；SecureJSON 主要针对 JSON 劫持，不替代输入验证和 CSP。
//
// 官方讲解重述：html/template 默认转义 HTML；API 应使用 c.JSON，让 Gin 自动设置 JSON Content-Type。
// c.SecureJSON 会添加 while(1); 前缀以防 JSON 劫持；nosniff 阻止浏览器把响应猜成 HTML。
package main

import "github.com/gin-gonic/gin"

func main() { // 【为便于运行补充】官网本节提供三个片段，这里用三个路由完整承载。
	r := gin.Default()

	r.GET("/json", func(c *gin.Context) {
		userInput := c.Query("input")
		// Gin 会自动为 JSON 响应设置 Content-Type。
		// 返回结构化数据时使用 c.JSON，而不是 c.String。
		c.JSON(200, gin.H{"input": userInput})
	})

	r.GET("/secure-json", func(c *gin.Context) {
		userInput := c.Query("input")
		c.SecureJSON(200, gin.H{"data": userInput})
	})

	r.GET("/headers", func(c *gin.Context) {
		// API 端点始终返回 JSON。
		c.Header("Content-Type", "application/json; charset=utf-8")
		c.Header("X-Content-Type-Options", "nosniff")
		c.JSON(200, gin.H{"message": "ok"}) // 【为便于运行补充】写出响应体。
	})

	r.Run()
}

/*
测试（官网未给 curl，按三个官方片段补充）：
  go run 05_XSS防护.go
  curl -i "http://localhost:8080/json?input=%3Cscript%3Ealert(1)%3C%2Fscript%3E"
  curl -i "http://localhost:8080/secure-json?input=test"
  curl -i http://localhost:8080/headers

预期：JSON 响应使用 application/json；SecureJSON 响应带防劫持前缀；headers 包含 nosniff。
常见失败：看到 JSON 中存在 <script> 字符串就认为脚本会执行；关键还在浏览器按何种 Content-Type 解释。
小练习：用 html/template 渲染相同输入，观察模板自动转义的结果。
*/
