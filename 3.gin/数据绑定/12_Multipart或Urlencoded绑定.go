/*
官方标题：Multipart/Urlencoded 绑定
来源：https://gin-gonic.com/zh-cn/docs/binding/multipart-urlencoded-binding/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：让同一登录接口自动绑定 multipart 与 urlencoded 表单。
前置知识：HTML 表单编码类型、HTTP 401。
易错点：字段名必须匹配 form 标签；缺必填字段是 400，凭据错误是 401，两者语义不同。

官方讲解重述：ShouldBind 根据 Content-Type 自动选择 multipart/form-data 或
application/x-www-form-urlencoded 绑定器。先验证输入完整性，再判断账号密码，是常见登录处理顺序。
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
