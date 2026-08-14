/*
本节：Multipart / Urlencoded 表单

学什么
  用 PostForm / DefaultPostForm 读请求体里的表单字段。

语法
  message := c.PostForm("message")
  nick := c.DefaultPostForm("nick", "anonymous")  // 缺失时用默认值
  c.JSON(200, gin.H{"message": message, "nick": nick})

掌握
  1. PostForm 同时支持 application/x-www-form-urlencoded 和 multipart/form-data
  2. DefaultPostForm 与 DefaultQuery 用法对称，只是数据来源是 body
  3. curl -d 发 urlencoded；curl -F 发 multipart，本例两种都能读

关键点
  - PostForm 不读 URL 查询参数，?nick=xx 对它无效
  - Content-Type 必须和请求体编码一致，否则读到空

对照：https://gin-gonic.com/zh-cn/docs/routing/multipart-urlencoded-form/
*/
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
