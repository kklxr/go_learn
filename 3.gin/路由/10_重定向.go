// 官方标题：重定向
// 来源：https://gin-gonic.com/zh-cn/docs/routing/redirects/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：区分 HTTP 与内部重定向
// 前置知识：3xx 与 Location
// 易错点：POST 慎用 301；HandleContext 不发 3xx
// 官方讲解重述：301/302 用于跳转；307/308 保留方法；内部重定向不经客户端。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	// 外部重定向（GET）
	router.GET("/old", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "https://www.google.com/")
	})

	// 从 POST 重定向——使用 302；需要保留方法时使用 307
	router.POST("/submit", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/result")
	})

	// 路由器内部重定向（没有 HTTP 往返）
	router.GET("/test", func(c *gin.Context) {
		c.Request.URL.Path = "/final"
		router.HandleContext(c)
	})

	router.GET("/final", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"hello": "world"})
	})

	router.GET("/result", func(c *gin.Context) {
		c.String(http.StatusOK, "Redirected here!")
	})

	router.Run(":8080")
}

/*
官方测试：curl -I http://localhost:8080/old；curl -X POST -I http://localhost:8080/submit；curl http://localhost:8080/test
预期：301、302、以及 200 {"hello":"world"}。
常见失败：curl 默认不跟随跳转，需加 -L。
小练习：比较 302 与 307。
*/
