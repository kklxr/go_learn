/*
本节：重定向

学什么
  区分 HTTP 跳转（c.Redirect）和路由器内部转发（HandleContext）。

语法
  c.Redirect(http.StatusMovedPermanently, "https://www.google.com/")  // 301
  c.Redirect(http.StatusFound, "/result")                             // 302
  c.Request.URL.Path = "/final"
  router.HandleContext(c)   // 内部转发，不发 3xx

掌握
  1. c.Redirect(code, url) 写 Location，客户端再发一次请求
  2. 301/302 常用于 GET；要保留 POST 方法用 307
  3. 改 Path 再 HandleContext：同一进程内换路由，客户端无感知

关键点
  - HandleContext 不是 HTTP 重定向，响应仍是目标路由的 200
  - curl 默认不跟随跳转，看 3xx 用 -I，跟随用 -L

对照：https://gin-gonic.com/zh-cn/docs/routing/redirects/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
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
