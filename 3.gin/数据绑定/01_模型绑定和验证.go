/*
官方标题：模型绑定和验证
来源：https://gin-gonic.com/zh-cn/docs/binding/binding-and-validation/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：理解结构体标签、自动绑定、required 验证，以及 Bind 与 ShouldBind 两组 API 的区别。
前置知识：HTTP 的 Content-Type、JSON/XML/表单、Go 结构体与 tag。
易错点：Content-Type 必须与请求体一致；Bind 系列出错后已写入 400，再改状态码会警告；binding:"required" 会把零值视作缺失。

官方讲解重述：Gin 可绑定 JSON、XML、YAML 和标准表单，并用 validator/v10 验证。Must bind
（Bind、BindJSON 等）自动中止并返回 400；Should bind（ShouldBind、ShouldBindJSON 等）
只返回 error，由业务代码决定响应。初学时优先使用 ShouldBind，错误处理更可控。嵌套结构体也要正确设置验证标签。
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// 从 JSON、XML 或表单绑定。保留官方 Login 名称和全部标签。
type Login struct {
	User     string `form:"user" json:"user" xml:"user"  binding:"required"`
	Password string `form:"password" json:"password" xml:"password" binding:"required"`
}
//绑定本质就是把请求参数填进结构体
func main() {
	router := gin.Default()
	// 从 JSON 绑定，例如：{"user": "manu", "password": "123"}。
	router.POST("/loginJSON", func(c *gin.Context) {
		var json Login
		// 【新手理解】读取请求体、反序列化和 required 验证在这一步依次完成。
		if err := c.ShouldBindJSON(&json); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if json.User != "manu" || json.Password != "123" {
			c.JSON(http.StatusUnauthorized, gin.H{"status": "unauthorized"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "you are logged in"})
	})
	// 从 XML 绑定：根元素内包含 <user>manu</user> 和 <password>123</password>。
	router.POST("/loginXML", func(c *gin.Context) {
		var xml Login
		if err := c.ShouldBindXML(&xml); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if xml.User != "manu" || xml.Password != "123" {
			c.JSON(http.StatusUnauthorized, gin.H{"status": "unauthorized"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "you are logged in"})
	})
	// 从 HTML 表单绑定，例如：user=manu&password=123。
	router.POST("/loginForm", func(c *gin.Context) {
		var form Login
		// Gin 会根据 Content-Type 推断使用哪个绑定器。
		if err := c.ShouldBind(&form); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if form.User != "manu" || form.Password != "123" {
			c.JSON(http.StatusUnauthorized, gin.H{"status": "unauthorized"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "you are logged in"})
	})
	// 监听并服务于 0.0.0.0:8080。
	router.Run(":8080")
}

/*
官方测试（先运行：go run 01_模型绑定和验证.go）：
curl -v -X POST http://localhost:8080/loginJSON -H "content-type: application/json" -d "{\"user\":\"manu\"}"
预期：HTTP 400；Password 的 required 验证失败。
成功请求补充：curl -X POST http://localhost:8080/loginJSON -H "content-type: application/json" -d "{\"user\":\"manu\",\"password\":\"123\"}"
预期：HTTP 200，{"status":"you are logged in"}。常见失败：漏 Content-Type、JSON 转义错误，或凭据不匹配得到 401。
小练习：把 Password 的 binding 标签临时改为 "-"，观察缺少密码时是否仍报验证错误。
*/
