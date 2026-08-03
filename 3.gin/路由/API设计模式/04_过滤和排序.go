// 官方标题：API 设计模式：过滤和排序
// 来源：https://gin-gonic.com/zh-cn/docs/routing/api-design/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：安全接收筛选排序参数
// 前置知识：REST API 与 JSON
// 易错点：排序字段必须允许列表验证
// 官方讲解重述：一致的参数名让 API 可预测，允许列表防止注入。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// GET /api/products?category=electronics&min_price=10&sort=price&order=asc
	r.GET("/api/products", func(c *gin.Context) {
		category := c.Query("category")
		minPrice := c.Query("min_price")
		maxPrice := c.Query("max_price")
		sortBy := c.DefaultQuery("sort", "created_at")
		order := c.DefaultQuery("order", "desc")

		// 使用允许列表验证排序字段，防止注入。
		allowed := map[string]bool{"created_at": true, "price": true, "name": true}
		if !allowed[sortBy] {
			sortBy = "created_at"
		}
		if order != "asc" && order != "desc" {
			order = "desc"
		}

		// 使用这些过滤条件构建并执行查询……
		_ = category
		_ = minPrice
		_ = maxPrice

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    []gin.H{},
			"filters": gin.H{
				"category":  category,
				"min_price": minPrice,
				"max_price": maxPrice,
				"sort":      sortBy,
				"order":     order,
			},
		})
	})

	r.Run(":8080")
}

/*
官网本页未提供 curl；以下是按官方路由的学习验证：
curl `"http://localhost:8080/api/products?category=electronics&min_price=10&sort=price&order=asc`"，预期 200 并回显 filters。
常见失败：同时只能运行本目录一个 main 文件。
小练习：为非法输入补充校验。
*/
