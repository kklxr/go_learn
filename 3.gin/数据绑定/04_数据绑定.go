/*
官方标题：数据绑定
来源：https://gin-gonic.com/zh-cn/docs/binding/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：建立 Gin 绑定系统总览，理解 Bind 与 ShouldBind。
前置知识：HTTP 请求体、Content-Type、Go 结构体标签。
易错点：官方本页代码是片段；下面 package/import 是【为便于运行补充】。实际项目通常优先 ShouldBind。

官方讲解重述：绑定把 JSON、XML、YAML、TOML、表单、query、URI 或 header 转成结构体，
再按 binding 标签验证。Bind 出错自动写 400；ShouldBind 返回 error，适合自定义错误 JSON。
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
