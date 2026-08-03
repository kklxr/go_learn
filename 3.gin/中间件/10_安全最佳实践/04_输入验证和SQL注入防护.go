// 官方标题：安全最佳实践（输入验证和 SQL 注入防护）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：用绑定标签验证输入，并理解参数化 SQL 为什么能防注入。
// 前置知识：了解 JSON 绑定、结构体标签和 database/sql 的占位符。
// 易错点：输入验证不能替代参数化查询；二者必须同时使用。不同数据库的占位符语法可能不同。
//
// 官方讲解重述：先用模型绑定限制格式和范围，再把值作为 SQL 参数传给驱动。禁止通过字符串拼接
// 构造 SQL；无论使用 database/sql、GORM 还是 sqlx，都应使用各自的参数占位能力。
package main

import (
	"github.com/gin-gonic/gin"
)

type CreateUser struct {
	Username string `json:"username" binding:"required,alphanum,min=3,max=30"`
	Email    string `json:"email"    binding:"required,email"`
	Age      int    `json:"age"      binding:"required,gte=1,lte=130"`
}

func createUserHandler(c *gin.Context) {
	var req CreateUser
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// req 现在已通过验证，可以继续安全处理。
	c.JSON(200, req) // 【为便于运行补充】官网片段验证成功后没有响应，这里回显已验证数据。
}

func main() { // 【为便于运行补充】官网本节是片段，这里补最小启动代码。
	r := gin.Default()
	r.POST("/users", createUserHandler)
	r.Run()
}

/*
官网 SQL 代码块（保留用于对照；不连接数据库，避免让危险语句成为可执行示例）：

  // 危险——存在 SQL 注入漏洞。
  row := db.QueryRow("SELECT id FROM users WHERE username = '" + username + "'")

  // 安全——参数化查询。
  row := db.QueryRow("SELECT id FROM users WHERE username = $1", username)

测试：
  go run 04_输入验证和SQL注入防护.go
  curl -i -X POST -H "Content-Type: application/json" -d '{"username":"alice","email":"alice@example.com","age":20}' http://localhost:8080/users
  curl -i -X POST -H "Content-Type: application/json" -d '{"username":"a!","email":"bad","age":0}' http://localhost:8080/users

预期：合法输入为 200；非法输入为 400 并包含验证错误。
常见失败：Windows PowerShell 旧版 curl 可能是 Invoke-WebRequest 别名，可改用 curl.exe。
小练习：为 Username 增加不区分大小写的唯一性检查；思考它应放在验证层还是数据库层。
*/
