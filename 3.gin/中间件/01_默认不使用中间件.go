// 官方标题：默认不使用中间件
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/without-middleware/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：理解 gin.Default() 与 gin.New() 的区别，并学会只挂载真正需要的中间件。
// 前置知识：知道路由引擎负责接收请求；了解 panic 会中断当前处理流程。
// 易错点：gin.New() 不包含日志和恢复能力；若不手动添加 Recovery，处理函数 panic 可能影响服务稳定性。
//
// 官方讲解重述：gin.Default() 创建引擎时会自动挂载 Logger 和 Recovery；gin.New() 创建的是
// 完全空白的引擎。需要结构化日志、自定义 panic 恢复，或希望精确控制中间件栈时，应从 gin.New() 开始。
// 【新手理解】可以把引擎看作一条流水线：Default 已装好“记录员”和“安全网”，New 则是一条空流水线。
// 【为什么】此例只挂载 Recovery，因此请求不会打印默认访问日志，但 panic 仍会被捕获并返回 500。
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
