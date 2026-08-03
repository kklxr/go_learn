// 官方标题：中间件
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：建立中间件洋葱模型的整体认识，并对比三种挂载范围。
// 前置知识：了解 gin.HandlerFunc、路由组和 c.Next。
// 易错点：更广范围中间件先进入；c.Next 后的代码逆序退出；示例中的业务函数是概念占位。
//
// 官方讲解重述：中间件与路由处理函数拥有相同签名。执行分为处理前和处理后，第一层中间件
// 最先开始、最后结束。Gin 支持全局、分组和单路由三种挂载方式。
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// 处理前阶段。
		c.Next()

		// 处理后阶段。
		latency := time.Since(start)
		log.Printf("Request took %v", latency)
	}
}

func main() {
	// 1. 全局：应用到所有路由。
	router := gin.New()
	router.Use(Logger(), Recovery())

	// 2. 分组：应用到组内所有路由。
	v1 := router.Group("/v1")
	v1.Use(AuthRequired())
	{
		v1.GET("/users", listUsers)
	}

	// 3. 单路由：只应用到这一条路由。
	router.GET("/benchmark", BenchmarkMiddleware(), benchHandler)
	router.Run(":8080")
}

// 【为便于运行补充】官网本页第二段是展示挂载方式的片段，以下为缺失符号的最小实现。
func Recovery() gin.HandlerFunc { return gin.Recovery() }
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Next()
	}
}
func BenchmarkMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) { c.Next() }
}
func listUsers(c *gin.Context)    { c.JSON(http.StatusOK, gin.H{"users": []string{}}) }
func benchHandler(c *gin.Context) { c.String(http.StatusOK, "benchmark") }

/*
测试（官网概览页未给 curl，按官方路由补充）：
  go run 07_中间件.go
  curl -i http://localhost:8080/v1/users
  curl -i -H "Authorization: demo" http://localhost:8080/v1/users
  curl -i http://localhost:8080/benchmark

预期：无认证头的 /v1/users 为 401；有认证头为 200；benchmark 为 200。
常见失败：把 c.Next 误认为启动 goroutine；它实际是同步进入后续处理链。
小练习：添加两个带 before/after 日志的全局中间件，写出并验证完整日志顺序。
*/
