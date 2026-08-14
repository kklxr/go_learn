/*
本节：错误处理中间件

学什么
  处理函数用 c.Error 挂错，中间件在 Next 后统一写 JSON。

语法
  c.Next()
  if len(c.Errors) > 0 {
    err := c.Errors.Last().Err
    c.JSON(http.StatusInternalServerError, gin.H{...})
  }
  c.Error(errors.New("something went wrong"))

掌握
  1. 只 new error 不会进 c.Errors，必须调用 c.Error(err)
  2. 错误中间件先 Next，再检查 c.Errors
  3. Last() 取本次请求最后一个错误

关键点
  - 处理函数已经写过响应，中间件再 JSON 可能重复写
  - ErrorHandler 要 Use 在业务路由之前

对照：https://gin-gonic.com/zh-cn/docs/middleware/error-handling-middleware/
*/
package main

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorHandler 捕获错误并返回一致的 JSON 错误响应。
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next() // 先处理请求。

		// 检查是否有错误被添加到上下文。
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": err.Error(),
			})
		}
	}
}

func main() {
	r := gin.Default()

	// 挂载错误处理中间件。
	r.Use(ErrorHandler())

	r.GET("/ok", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Everything is fine!",
		})
	})

	r.GET("/error", func(c *gin.Context) {
		c.Error(errors.New("something went wrong"))
	})

	r.Run(":8080")
}

/*
官方测试：
  go run 05_错误处理中间件.go
  curl http://localhost:8080/ok
  # 输出：{"message":"Everything is fine!","success":true}
  curl http://localhost:8080/error
  # 输出：{"message":"something went wrong","success":false}

预期：两个请求均按官网示例返回；/error 的示例状态码是 500。
常见失败：处理函数已经写过响应后再由中间件写 JSON，可能形成重复写响应。
小练习：自定义一个“未找到”错误类型，并在中间件中把它映射为 404。
*/
