// 官方标题：中间件中的 Goroutine
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/goroutines-inside-a-middleware/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：在后台 goroutine 中安全读取请求信息，并理解为什么必须使用 c.Copy()。
// 前置知识：了解 goroutine、time.Sleep 和请求上下文。
// 易错点：绝不能在异步 goroutine 中持有原始 *gin.Context；副本用于只读，不应在异步任务中写响应。
//
// 官方讲解重述：Gin 用 sync.Pool 复用 Context。处理函数返回后，原 Context 可能立刻服务另一个请求；
// 后台任务继续读写它会造成竞态、数据损坏或 panic。c.Copy 创建与池生命周期分离的只读快照。
package main

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/long_async", func(c *gin.Context) {
		// 创建一个供 goroutine 使用的副本。
		cCp := c.Copy()

		go func() {
			// 使用 time.Sleep 模拟耗时 5 秒的任务。
			time.Sleep(5 * time.Second)

			// 注意：这里使用复制后的上下文 cCp，这一点非常重要。
			log.Println("Done! in path " + cCp.Request.URL.Path)
		}()
	})

	router.GET("/long_sync", func(c *gin.Context) {
		// 使用 time.Sleep 模拟耗时 5 秒的任务。
		time.Sleep(5 * time.Second)

		// 没有使用 goroutine，因此不需要复制上下文。
		log.Println("Done! in path " + c.Request.URL.Path)
	})

	// 监听并服务于 0.0.0.0:8080。
	router.Run(":8080")
}

/*
测试（官网未给出命令，按官方路由补充）：
  go run 08_中间件中的Goroutine.go
  curl -i http://localhost:8080/long_async
  curl -i http://localhost:8080/long_sync

预期：异步请求几乎立即返回 200，约 5 秒后打印路径；同步请求约 5 秒后才返回 200。
常见失败：异步闭包直接引用 c，会与 Context 复用产生数据竞态。
小练习：连续快速请求 /long_async，并让日志同时打印 cCp.Request.URL.RawQuery。
*/
