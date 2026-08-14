/*
本节：Multipart 或 Urlencoded 绑定

学什么
  同一登录接口用 ShouldBind，自动绑定 multipart 与 urlencoded 表单。

语法
  User     string `form:"user" binding:"required"`
  Password string `form:"password" binding:"required"`
  err := c.ShouldBind(&form)

掌握
  1. ShouldBind 按 Content-Type 选 multipart 或 urlencoded 绑定器
  2. 缺 required 字段返回 error，业务写 400
  3. 绑定成功后再比账号密码；凭据错是 401，不是绑定失败

关键点
  - 字段名必须匹配 form 标签
  - 手动写 multipart Content-Type 却漏 boundary 会解析失败，让 curl -F 自动生成

对照：https://gin-gonic.com/zh-cn/docs/binding/multipart-urlencoded-binding/
*/
package main

import (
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
		// ShouldBind 会根据 Content-Type 自动选择正确的绑定器。
		if err := c.ShouldBind(&form); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if form.User == "user" && form.Password == "password" {
			c.JSON(http.StatusOK, gin.H{"status": "you are logged in"})
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"status": "unauthorized"})
		}
	})
	router.Run(":8080")
}

/*
官方测试（go run 12_Multipart或Urlencoded绑定.go）：
curl -X POST http://localhost:8080/login -F "user=user" -F "password=password"
curl -X POST http://localhost:8080/login -d "user=user&password=password"
两者预期 HTTP 200：{"status":"you are logged in"}。错误凭据预期 401；只传 user 预期 400 required 错误。
常见失败：手动设置 multipart Content-Type 却漏 boundary；让 curl -F 自动生成。小练习：给 User 增加 min=3。
*/
