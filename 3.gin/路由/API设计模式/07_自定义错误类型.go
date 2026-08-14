/*
本节：自定义错误类型

学什么
  handler 只 c.Error(err)，统一中间件在 c.Next() 之后识别 AppError 并写 JSON。

语法
  type AppError struct { Status int; Code, Message string }
  func (e *AppError) Error() string { return e.Message }
  _ = c.Error(ErrNotFound)           // handler 里只登记错误
  // 中间件：
  c.Next()
  err := c.Errors.Last().Err
  var appErr *AppError
  if errors.As(err, &appErr) { c.JSON(appErr.Status, ...) }

掌握
  1. AppError 实现 error 接口，并携带 HTTP 状态码、业务 code
  2. c.Error 把错误推进 c.Errors，不直接写响应
  3. 错误中间件必须先 c.Next()，回来再看 c.Errors

关键点
  - 中间件写在 Next 前面会看不到后续 handler 登记的错误
  - errors.As 要传 *AppError 指针；对不上就走 500 INTERNAL

对照：https://gin-gonic.com/zh-cn/docs/routing/api-design/
*/
package main

import (
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
)

// AppError 表示结构化 API 错误。
type AppError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

var (
	ErrNotFound     = &AppError{Status: 404, Code: "NOT_FOUND", Message: "resource not found"}
	ErrUnauthorized = &AppError{Status: 401, Code: "UNAUTHORIZED", Message: "authentication required"}
	ErrBadRequest   = &AppError{Status: 400, Code: "BAD_REQUEST", Message: "invalid request"}
)

// ErrorHandler 是捕获通过 c.Error() 设置的错误的中间件。
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err
		var appErr *AppError
		if errors.As(err, &appErr) {
			c.JSON(appErr.Status, gin.H{
				"success": false,
				"error":   gin.H{"code": appErr.Code, "message": appErr.Message},
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   gin.H{"code": "INTERNAL", "message": "an unexpected error occurred"},
			})
		}
	}
}

func main() {
	r := gin.Default()

	r.Use(ErrorHandler())

	r.GET("/api/items/:id", func(c *gin.Context) {
		id := c.Param("id")
		if id == "0" {
			_ = c.Error(ErrNotFound)
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"id": id}})
	})

	r.Run(":8080")
}

/*
官网本页未提供 curl；以下是按官方路由的学习验证：
curl http://localhost:8080/api/items/0；curl http://localhost:8080/api/items/1，预期 404 错误与 200 数据。
常见失败：同时只能运行本目录一个 main 文件。
小练习：为非法输入补充校验。
*/
