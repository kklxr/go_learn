/*
本节：过滤和排序

学什么
  用 Query 收筛选/排序参数，并用允许列表校验 sort、order，防止注入。

语法
  category := c.Query("category")
  sortBy := c.DefaultQuery("sort", "created_at")
  order := c.DefaultQuery("order", "desc")
  allowed := map[string]bool{"created_at": true, "price": true, "name": true}
  if !allowed[sortBy] { sortBy = "created_at" }
  if order != "asc" && order != "desc" { order = "desc" }

掌握
  1. 筛选值用 c.Query，可空；排序用 DefaultQuery 给默认值
  2. sort 字段必须走允许列表，不能把用户输入直接拼进 SQL ORDER BY
  3. order 只允许 asc / desc 两个字面量

关键点
  - 不在允许列表里的 sort 要回落到默认字段，不要原样使用
  - 参数名保持稳定（category、min_price、sort、order），客户端才好对接

对照：https://gin-gonic.com/zh-cn/docs/routing/api-design/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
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
