// 官方标题：查询字符串和表单
// 来源：https://gin-gonic.com/zh-cn/docs/routing/query-and-post-form/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：分别读取 URL 与请求体
// 前置知识：Query 和 PostForm
// 易错点：二者不会交叉读取
// 官方讲解重述：查询参数常放定位/分页，表单 body 放提交内容。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
// c.Query("key") / c.DefaultQuery("key", "default") —— 从 URL 查询字符串读取。
// c.PostForm("key") / c.DefaultPostForm("key", "default") —— 从 application/x-www-form-urlencoded 或 multipart/form-data 请求体读取。
package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.POST("/post", func(c *gin.Context) {
		id := c.Query("id")
		page := c.DefaultQuery("page", "0")
		name := c.PostForm("name")
		message := c.PostForm("message")

		fmt.Printf("id: %s; page: %s; name: %s; message: %s\n", id, page, name, message)
		c.String(http.StatusOK, "id: %s; page: %s; name: %s; message: %s", id, page, name, message)
	})

	router.Run(":8080")
}

/*
官方测试：curl -X POST "http://localhost:8080/post?id=1234&page=1" -d "name=manu&message=this_is_great"
预期：200，输出 id、page、name、message。
常见失败：把 id 放入 -d 后 Query 仍读不到。
小练习：省略 page 验证默认 0。
*/
