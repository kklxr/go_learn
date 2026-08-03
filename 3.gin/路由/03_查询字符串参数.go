// 官方标题：查询字符串参数
// 来源：https://gin-gonic.com/zh-cn/docs/routing/querystring-param/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：使用 Query 与 DefaultQuery
// 前置知识：URL 查询字符串
// 易错点：Query 缺失时返回空串
// 官方讲解重述：查询字符串位于 ? 后；DefaultQuery 可提供默认值。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	// 查询字符串参数使用已有的底层 request 对象解析。
	// 此请求对应的 URL：/welcome?firstname=Jane&lastname=Doe
	router.GET("/welcome", func(c *gin.Context) {
		firstname := c.DefaultQuery("firstname", "Guest")
		lastname := c.Query("lastname") // shortcut for c.Request.URL.Query().Get("lastname")

		c.String(http.StatusOK, "Hello %s %s", firstname, lastname)
	})
	router.Run(":8080")
}

/*
官方测试：curl "http://localhost:8080/welcome?firstname=Jane&lastname=Doe"；curl "http://localhost:8080/welcome?lastname=Doe"
预期：200，输出 Hello Jane Doe、Hello Guest Doe。
常见失败：PowerShell 中含 & 的 URL 必须加引号。
小练习：增加 title 默认值。
*/
