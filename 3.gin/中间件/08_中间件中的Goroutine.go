/*
本节：中间件中的 Goroutine

学什么
  后台 goroutine 必须用 c.Copy() 读请求，不能持有原 Context。

语法
  cCp := c.Copy()
  go func() {
    log.Println("Done! in path " + cCp.Request.URL.Path)
  }()
  log.Println("Done! in path " + c.Request.URL.Path)

掌握
  1. 同步代码直接用 c；异步必须 Copy
  2. Copy 得到与请求池分离的只读快照
  3. 异步任务里不要用副本写响应

关键点
  - 处理函数返回后原 Context 会被复用，异步再读会竞态
  - 副本只读，不要在 goroutine 里 cCp.JSON

对照：https://gin-gonic.com/zh-cn/docs/middleware/goroutines-inside-a-middleware/
*/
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
