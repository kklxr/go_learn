/*
本节：一致响应格式

学什么
  用统一信封结构体 + OK/Fail 辅助函数，所有接口按同一 JSON 形状返回。

语法
  type Response struct {
      Success bool        `json:"success"`
      Data    interface{} `json:"data,omitempty"`
      Error   *ErrorInfo  `json:"error,omitempty"`
      Meta    *Meta       `json:"meta,omitempty"`
  }
  OK(c, data)                              // 200 + success=true
  Fail(c, http.StatusNotFound, "USER_NOT_FOUND", "no user with that ID")

掌握
  1. 成功走 Data，失败走 Error，客户端始终解析同一套字段
  2. omitempty：空指针/零值字段不会出现在 JSON 里
  3. 处理函数里不要直接 c.JSON 散写结构，统一走 OK/Fail

关键点
  - Error 必须是指针，失败时才序列化；值类型零值也会被 omitempty 丢掉
  - id=="0" 本例用 Fail 返回 404，成功用 OK 包一层 data

对照：https://gin-gonic.com/zh-cn/docs/routing/api-design/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// Response 是标准 API 信封结构。
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Meta struct {
	Page       int `json:"page,omitempty"`
	PerPage    int `json:"per_page,omitempty"`
	Total      int `json:"total,omitempty"`
	TotalPages int `json:"total_pages,omitempty"`
}

// OK 发送成功响应。
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
	})
}
func Error(c *gin.Context, status int, code, message string) {
	c.JSON(status, Response{
		Success: false,
		Error:   &ErrorInfo{Code: code, Message: message},
	})
}

// Fail 发送错误响应。
func Fail(c *gin.Context, status int, code, message string) {
	c.JSON(status, Response{
		Success: false,
		Error:   &ErrorInfo{Code: code, Message: message},
	})
}

func main() {
	r := gin.Default()

	r.GET("/api/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		// 模拟一次查询
		if id == "0" {
			Fail(c, http.StatusNotFound, "USER_NOT_FOUND", "no user with that ID")
			return
		}
		OK(c, gin.H{"id": id, "name": "Alice"})
	})

	r.Run(":8080")
}

/*
官网本页未提供 curl；以下是按官方路由的学习验证：
curl http://localhost:8080/api/users/1；curl http://localhost:8080/api/users/0，预期 200 成功信封与 404 错误信封。
常见失败：同时只能运行本目录一个 main 文件。
小练习：为非法输入补充校验。
*/
