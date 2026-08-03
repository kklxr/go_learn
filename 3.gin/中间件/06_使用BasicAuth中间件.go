// 官方标题：使用 BasicAuth 中间件
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/using-basicauth-middleware/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：用 gin.BasicAuth 保护路由组，并获取认证成功的用户名。
// 前置知识：了解 HTTP Authorization 请求头和路由分组。
// 易错点：BasicAuth 只是 Base64 编码而非加密，生产环境必须使用 HTTPS；不要硬编码或提交明文凭据。
//
// 官方讲解重述：gin.BasicAuth 接收 gin.Accounts（map[string]string 的快捷类型），认证通过后
// 将用户名存入 gin.AuthUserKey。实际项目应从环境变量、密钥管理器或保存密码哈希的数据库加载凭据。
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 模拟一些私有数据。
var secrets = gin.H{
	"foo":    gin.H{"email": "foo@bar.com", "phone": "123433"},
	"austin": gin.H{"email": "austin@example.com", "phone": "666"},
	"lena":   gin.H{"email": "lena@example.com", "phone": "523443"},
}

func main() {
	router := gin.Default()

	// 路由组使用 gin.BasicAuth() 中间件。
	// gin.Accounts 是 map[string]string 的快捷类型。
	authorized := router.Group("/admin", gin.BasicAuth(gin.Accounts{
		"foo":    "bar",
		"austin": "1234",
		"lena":   "hello2",
		"manu":   "4321",
	}))

	// /admin/secrets 端点。
	// 访问 localhost:8080/admin/secrets。
	authorized.GET("/secrets", func(c *gin.Context) {
		// 获取 BasicAuth 中间件设置的用户。
		user := c.MustGet(gin.AuthUserKey).(string)
		if secret, ok := secrets[user]; ok {
			c.JSON(http.StatusOK, gin.H{"user": user, "secret": secret})
		} else {
			c.JSON(http.StatusOK, gin.H{"user": user, "secret": "NO SECRET :("})
		}
	})

	// 监听并服务于 0.0.0.0:8080。
	router.Run(":8080")
}

/*
官方测试（curl 的 -u 提供用户名和密码）：
  go run 06_使用BasicAuth中间件.go
  curl -u foo:bar http://localhost:8080/admin/secrets
  # => {"secret":{"email":"foo@bar.com","phone":"123433"},"user":"foo"}
  curl -u foo:wrongpassword http://localhost:8080/admin/secrets
  curl http://localhost:8080/admin/secrets

预期：正确凭据为 200；错误密码或无凭据均为 401 Unauthorized。
常见失败：把 BasicAuth 用在 HTTP 公网连接会泄漏可解码的凭据。
小练习：使用 manu:4321 访问，观察没有私有数据时的响应。
*/
