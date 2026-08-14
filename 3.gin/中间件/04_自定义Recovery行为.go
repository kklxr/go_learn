/*
本节：自定义 Recovery 行为

学什么
  用 gin.CustomRecovery 捕获 panic，并定制 500 响应。

语法
  r.Use(gin.Logger())
  r.Use(gin.CustomRecovery(func(c *gin.Context, recovered any) {
    if err, ok := recovered.(string); ok {
      c.String(http.StatusInternalServerError, fmt.Sprintf("error: %s", err))
    }
    c.AbortWithStatus(http.StatusInternalServerError)
  }))

掌握
  1. 回调第二个参数 recovered 类型是 any
  2. 示例先断言 string，再用 String 写出
  3. 恢复函数里要 AbortWithStatus，打断后续链

关键点
  - panic(123) 不是 string，if 不进但仍会 500
  - 生产环境不要把 panic 原文写进响应体

对照：https://gin-gonic.com/zh-cn/docs/middleware/custom-recovery/
*/
package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// 默认创建一个不带任何中间件的路由器。
	r := gin.New()

	// 全局日志中间件会把日志写入 gin.DefaultWriter；默认输出到 os.Stdout。
	r.Use(gin.Logger())

	// Recovery 从 panic 中恢复；此处按官网示例自定义 500 响应。
	r.Use(gin.CustomRecovery(func(c *gin.Context, recovered any) {
		if err, ok := recovered.(string); ok {
			c.String(http.StatusInternalServerError, fmt.Sprintf("error: %s", err))
		}

		c.AbortWithStatus(http.StatusInternalServerError)
	}))

	r.GET("/panic", func(c *gin.Context) {
		// 使用字符串触发 panic；自定义中间件可将其保存到数据库或报告给用户。
		panic("foo")
	})

	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "ohai")
	})

	// 监听并服务于 0.0.0.0:8080。
	r.Run(":8080")
}

/*
官方测试与预期：
  go run 04_自定义Recovery行为.go
  curl http://localhost:8080/panic
  # => error: foo（HTTP 500）
  curl http://localhost:8080/
  # => ohai（HTTP 200，说明服务器仍在运行）

常见失败：panic(123) 不是 string，示例的类型断言不会写 error 文本，但仍返回 500。
小练习：用 fmt.Sprint(recovered) 同时处理字符串和其他 panic 值，并思考生产环境应返回什么。
*/
