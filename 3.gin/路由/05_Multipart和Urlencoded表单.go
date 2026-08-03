// 官方标题：Multipart/Urlencoded 表单
// 来源：https://gin-gonic.com/zh-cn/docs/routing/multipart-urlencoded-form/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：读取两类表单字段
// 前置知识：POST 与 Content-Type
// 易错点：PostForm 不读取 URL 查询参数
// 官方讲解重述：PostForm 与 DefaultPostForm 同时支持 urlencoded 和 multipart 表单。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
package main

import (
	// "net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.POST("/form_post", func(c *gin.Context) {
		message := c.PostForm("message")
		nick := c.DefaultPostForm("nick", "anonymous")

		c.JSON(200, gin.H{
			"status":  "posted",
			"message": message,
			"nick":    nick,
		})
	})
	router.Run(":8080")
}

/*
官方测试：curl -X POST http://localhost:8080/form_post -d "message=hello&nick=world"；curl -X POST http://localhost:8080/form_post -F "message=hello" -F "nick=world"
预期：200；缺少 nick 时为 anonymous。
常见失败：请求体编码与 Content-Type 不匹配。
小练习：增加 city 默认值。
*/
