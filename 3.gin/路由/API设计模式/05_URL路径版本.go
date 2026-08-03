// 官方标题：API 设计模式：URL 路径版本管理
// 来源：https://gin-gonic.com/zh-cn/docs/routing/api-design/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：通过路径区分 API 版本
// 前置知识：REST API 与 JSON
// 易错点：版本前缀属于公开契约
// 官方讲解重述：URL 版本显式、路由简单且便于 curl。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	v1 := r.Group("/api/v1")
	{
		v1.GET("/users", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"version": "v1", "users": []string{}})
		})
	}

	v2 := r.Group("/api/v2")
	{
		v2.GET("/users", func(c *gin.Context) {
			// v2 返回不同的数据结构
			c.JSON(http.StatusOK, gin.H{
				"version": "v2",
				"data":    []gin.H{},
				"meta":    gin.H{"total": 0},
			})
		})
	}

	r.Run(":8080")
}

/*
官网本页未提供 curl；以下是按官方路由的学习验证：
curl http://localhost:8080/api/v1/users；curl http://localhost:8080/api/v2/users，预期结构不同。
常见失败：同时只能运行本目录一个 main 文件。
小练习：为非法输入补充校验。
*/
