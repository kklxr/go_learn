/*
本节：输入验证和 SQL 注入防护

学什么
  用 ShouldBindJSON 加 binding 标签拦非法输入，再拿已校验字段做事。

语法
  type CreateUser struct {
    Username string `json:"username" binding:"required,alphanum,min=3,max=30"`
    Email    string `json:"email"    binding:"required,email"`
    Age      int    `json:"age"      binding:"required,gte=1,lte=130"`
  }
  if err := c.ShouldBindJSON(&req); err != nil {
    c.JSON(400, gin.H{"error": err.Error()})
  }

掌握
  1. binding 标签在绑定时校验，失败返回 error
  2. 先判 err 再使用 req，不要绑完直接用
  3. 本文件可运行部分只演示绑定，没有连库

关键点
  - ShouldBindJSON 失败要自己写 400，Gin 不会自动响应
  - 校验过的字符串仍不能拼进 SQL，查询要用占位符

对照：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
*/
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
