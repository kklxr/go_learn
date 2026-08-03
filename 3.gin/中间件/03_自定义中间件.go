// 官方标题：自定义中间件
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/custom-middleware/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：编写返回 gin.HandlerFunc 的中间件，理解 c.Next 前后两个阶段以及上下文传值。
// 前置知识：了解闭包、time.Now/time.Since 和类型断言。
// 易错点：MustGet 在键不存在或类型断言失败时会 panic；认证失败时应 Abort，不能继续 Next。
//
// 官方讲解重述：c.Next 前适合记录开始时间、验证令牌或 c.Set；调用 c.Next 后控制权进入
// 下游处理函数，等下游结束再回来执行后半段。c.Abort 可短路剩余处理链。
// 【新手理解】这与前端拦截器的“请求前/响应后”阶段相似。
package main

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		t := time.Now()

		// 设置示例变量；当前请求后续处理函数可以读取。
		c.Set("example", "12345")

		// 请求前阶段到此结束。
		c.Next()

		// 请求后阶段：只有下游处理完成，代码才会继续到这里。
		latency := time.Since(t)
		log.Print(latency)

		// 获取即将发送的响应状态码。
		status := c.Writer.Status()
		log.Println(status)
	}
}

func main() {
	r := gin.New()
	r.Use(Logger())

	r.GET("/test", func(c *gin.Context) {
		example := c.MustGet("example").(string)

		// 将打印："12345"。
		log.Println(example)
	})

	// 监听并服务于 0.0.0.0:8080。
	r.Run(":8080")
}

/*
官方测试：
  go run 03_自定义中间件.go
  curl http://localhost:8080/test

预期：HTTP 200；服务器日志依次出现 12345、请求耗时和 200。
常见失败：删除 c.Set 后 MustGet 会 panic；忘记 c.Next 会跳过后续处理函数。
小练习：在 c.Next 前后各打印一行，再增加第二个中间件，观察洋葱顺序。
*/
