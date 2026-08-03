// 官方标题：API 设计模式：基于游标的分页
// 来源：https://gin-gonic.com/zh-cn/docs/routing/api-design/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：理解 cursor 翻页
// 前置知识：REST API 与 JSON
// 易错点：游标必须唯一且稳定排序
// 官方讲解重述：避免大 offset，把末项 ID 传给下一页。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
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
