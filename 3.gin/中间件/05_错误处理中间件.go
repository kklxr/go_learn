// 官方标题：错误处理中间件
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/error-handling-middleware/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：用 c.Error 收集错误，并在统一中间件中输出一致 JSON。
// 前置知识：了解 errors.New、JSON 响应和 c.Next 洋葱模型。
// 易错点：仅创建 err 不会自动进入 c.Errors，必须调用 c.Error(err)；错误处理应在 c.Next 后检查。
//
// 官方讲解重述：集中错误处理减少每个 REST 处理函数中的重复代码。业务处理只负责把错误挂到
// Context，中间件在请求结束后读取最后一个错误并生成统一响应。可继续扩展错误类型到状态码的映射。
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
