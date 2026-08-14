/*
本节：数据绑定

学什么
  Gin 绑定总览：ShouldBind 按 Content-Type 把请求填进结构体并做验证。

语法
  User     string `form:"user" binding:"required"`
  Password string `form:"password" binding:"required"`
  err := c.ShouldBind(&form)

掌握
  1. ShouldBind 检查 Content-Type 并自动选择绑定引擎
  2. binding:"required" 缺失字段返回 error
  3. 出错时由业务代码写 JSON 400，而不是自动中止

关键点
  - JSON 请求漏 application/json 会选错绑定器
  - 缺任一 required 字段即失败，不会部分填完再继续

对照：https://gin-gonic.com/zh-cn/docs/binding/
*/
package main // 【为便于运行补充】官方快速示例从 type LoginForm 开始。

import ( // 【为便于运行补充】
	"github.com/gin-gonic/gin"
	"net/http"
)

type LoginForm struct {
	User     string `form:"user" binding:"required"`
	Password string `form:"password" binding:"required"`
}

func main() {
	router := gin.Default()
	router.POST("/login", func(c *gin.Context) {
		var form LoginForm
		// ShouldBind 检查 Content-Type 并自动选择绑定引擎。
		if err := c.ShouldBind(&form); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "logged in"})
	})
	router.Run(":8080")
}

/*
官方页面未给 curl；按官方快速示例测试（go run 04_数据绑定.go）：
curl -X POST http://localhost:8080/login -d "user=manu&password=123"
预期 HTTP 200：{"status":"logged in"}；缺任一字段预期 400。常见失败：JSON 漏 application/json 会选错绑定器。
小练习：增加 Email，并用 binding:"required,email" 验证。
*/
