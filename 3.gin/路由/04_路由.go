// 官方标题：路由
// 来源：https://gin-gonic.com/zh-cn/docs/routing/index/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：理解最小路由注册流程
// 前置知识：HTTP 方法与处理函数
// 易错点：方法和路径共同决定路由
// 官方讲解重述：Gin 基于 httprouter 的基数树匹配；注册需要方法、URL 模式和处理函数。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/hello", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello, World!")
	})

	router.POST("/users", func(c *gin.Context) {
		name := c.PostForm("name")
		c.JSON(http.StatusCreated, gin.H{"user": name})
	})

	router.Run(":8080")
}

/*
测试：curl http://localhost:8080/hello；curl -X POST http://localhost:8080/users -d "name=Alice"
预期：200 Hello, World!；201 {"user":"Alice"}。
常见失败：404 表示方法或路径不匹配；端口占用会导致启动失败。
小练习：增加一个 DELETE 路由。
*/
