// 官方标题：API 设计模式：基于请求头的版本管理
// 来源：https://gin-gonic.com/zh-cn/docs/routing/api-design/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：通过中间件读取版本头
// 前置知识：REST API 与 JSON
// 易错点：缺省版本为 v1
// 官方讲解重述：URL 更整洁，但客户端必须设置 Accept-Version。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// VersionMiddleware 从 Accept-Version 请求头读取 API 版本。
func VersionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		version := c.GetHeader("Accept-Version")
		if version == "" {
			version = "v1" // 默认版本
		}
		c.Set("api_version", version)
		c.Next()
	}
}

func main() {
	r := gin.Default()

	r.Use(VersionMiddleware())

	r.GET("/api/users", func(c *gin.Context) {
		version := c.GetString("api_version")

		switch version {
		case "v2":
			c.JSON(http.StatusOK, gin.H{"version": "v2", "data": []gin.H{}})
		default:
			c.JSON(http.StatusOK, gin.H{"version": "v1", "users": []string{}})
		}
	})

	r.Run(":8080")
}

/*
官网本页未提供 curl；以下是按官方路由的学习验证：
curl http://localhost:8080/api/users；curl -H `"Accept-Version: v2`" http://localhost:8080/api/users，预期 v1/v2。
常见失败：同时只能运行本目录一个 main 文件。
小练习：为非法输入补充校验。
*/
