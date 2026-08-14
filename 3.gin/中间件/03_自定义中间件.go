/*
本节：自定义中间件

学什么
  写返回 gin.HandlerFunc 的函数，用 c.Next 分成请求前/后两段。

语法
  func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
      c.Set("example", "12345")
      c.Next()
      status := c.Writer.Status()
    }
  }
  example := c.MustGet("example").(string)

掌握
  1. 中间件签名与处理函数相同：func(*gin.Context)
  2. Next 前 Set/计时，Next 后读耗时和 Writer.Status
  3. 下游用 MustGet 取出当前请求里 Set 的值

关键点
  - 忘记 Next 会跳过后续处理函数
  - MustGet 键不存在或断言失败会 panic

对照：https://gin-gonic.com/zh-cn/docs/middleware/custom-middleware/
*/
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
