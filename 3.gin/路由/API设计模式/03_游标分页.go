/*
本节：游标分页

学什么
  用上一页最后一条的 ID 当 cursor，响应里带回 next_cursor 供下一页使用。

语法
  cursor := c.Query("cursor")                              // 空表示第一页
  limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
  c.JSON(200, gin.H{"data": events, "next_cursor": next})  // 空串表示没有下一页

掌握
  1. 请求：GET /api/events?cursor=100&limit=10
  2. 服务端按 cursor 之后取 limit 条，把末项 ID 放进 next_cursor
  3. 客户端拿 next_cursor 再请求，而不是 offset+=limit

关键点
  - 游标依赖稳定唯一排序（通常是 ID），否则会漏数据或重复
  - next_cursor 为空表示没有更多页

对照：https://gin-gonic.com/zh-cn/docs/routing/api-design/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func main() {
	r := gin.Default()

	r.GET("/api/events", func(c *gin.Context) {
		cursor := c.Query("cursor") // 例如上一页最后一条事件的 ID
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

		if limit > 100 {
			limit = 100
		}

		// events, nextCursor := db.ListEvents(cursor, limit)
		_ = cursor

		c.JSON(http.StatusOK, gin.H{
			"success":     true,
			"data":        []gin.H{}, // events
			"next_cursor": "",        // nextCursor (empty string means no more pages)
		})
	})

	r.Run(":8080")
}

/*
官网本页未提供 curl；以下是按官方路由的学习验证：
curl `"http://localhost:8080/api/events?cursor=100&limit=10`"，预期 200 并含 next_cursor。
常见失败：同时只能运行本目录一个 main 文件。
小练习：为非法输入补充校验。
*/
