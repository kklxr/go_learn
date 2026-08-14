/*
本节：XSS 防护

学什么
  用 c.JSON / c.SecureJSON 回用户输入，并手动补 nosniff 头。

语法
  userInput := c.Query("input")
  c.JSON(200, gin.H{"input": userInput})
  c.SecureJSON(200, gin.H{"data": userInput})
  c.Header("X-Content-Type-Options", "nosniff")

掌握
  1. 结构化数据用 c.JSON，不要用 c.String
  2. SecureJSON 会加 while(1); 前缀
  3. Header 要在写 body 之前调用

关键点
  - JSON 里出现 script 标签字符串不等于浏览器会执行
  - SecureJSON 防的是 JSON 劫持，不替代绑定校验

对照：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
*/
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
