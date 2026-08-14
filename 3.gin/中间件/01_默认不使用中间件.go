/*
本节：默认不使用中间件

学什么
  用 gin.New() 创建空白引擎，再按需 Use 真正要的中间件。

语法
  r := gin.New()
  r.Use(gin.Recovery())
  r.GET("/ping", handler)
  r.Run(":8080")

掌握
  1. gin.New() 不带 Logger/Recovery；gin.Default() 会自动挂两者
  2. Use 写在路由注册前，之后的路由都会经过它
  3. 只挂 Recovery 时，终端不会出现默认访问日志

关键点
  - New 引擎遇到 panic 不会自动恢复，必须自己 Use(gin.Recovery())
  - Use 写在路由之后，已注册路由拿不到这条中间件

对照：https://gin-gonic.com/zh-cn/docs/middleware/without-middleware/
*/
package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// 创建一个不带任何中间件的空白引擎。
	r := gin.New()

	// 只挂载真正需要的中间件。
	r.Use(gin.Recovery())

	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	log.Fatal(r.Run(":8080"))
}

/*
测试（官方页面未给出命令，按官方路由进行浏览器/curl 验证）：
  go run 01_默认不使用中间件.go
  curl -i http://localhost:8080/ping

预期：HTTP 200，响应体为 pong；终端不会出现 gin.Logger 的访问日志。
常见失败：端口被占用会使 Run 返回错误，log.Fatal 随即结束程序。
小练习：把 gin.Recovery() 注释掉，再新增一个会 panic 的路由，对比两种行为。
*/
