// 官方标题：会话管理（会话选项、可用后端与 Session/JWT 对比）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/session-management/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：配置会话 cookie 的范围、寿命和安全属性，并理解选择 Session 或 JWT 的依据。
// 前置知识：了解 Cookie Path、SameSite、HttpOnly、Secure。
// 易错点：生产环境应始终设置 HttpOnly 和 Secure；但本地纯 HTTP 开发时 Secure cookie 不会被客户端回传。
//
// 官方讲解重述：Path 控制 cookie 路径范围；MaxAge 以秒计，-1 删除、0 表示浏览器会话；
// HttpOnly 阻止 JavaScript 读取；Secure 只经 HTTPS 发送；SameSite 控制跨站行为。
// 后端可选 Cookie、Redis、Memcached、MongoDB、PostgreSQL。Session 易撤销但多实例需共享存储；
// JWT 无状态、适合跨微服务，但撤销更困难且令牌大小受限。
package main

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() { // 【为便于运行补充】官网本节只给 session.Options 片段。
	r := gin.Default()
	store := cookie.NewStore([]byte("your-secret-key"))
	r.Use(sessions.Sessions("mysession", store))

	r.GET("/options", func(c *gin.Context) {
		session := sessions.Default(c)
		session.Options(sessions.Options{
			Path:     "/",
			MaxAge:   3600, // 会话在 1 小时（秒）后过期。
			HttpOnly: true, // 阻止 JavaScript 访问。
			Secure:   true, // 仅通过 HTTPS 发送。
			SameSite: http.SameSiteLaxMode,
		})
		session.Set("configured", true) // 【为便于运行补充】触发写 cookie。
		session.Save()
		c.JSON(http.StatusOK, gin.H{"message": "session options configured"})
	})

	r.Run(":8080")
}

/*
测试：
  go run 03_会话选项.go
  curl -i http://localhost:8080/options

预期：HTTP 200，Set-Cookie 中可看到 Path、Max-Age、HttpOnly、Secure、SameSite 等属性。
常见失败：在 http://localhost 下期待客户端回传 Secure cookie；Secure 属性要求 HTTPS。
小练习：仅在开发环境把 Secure 改为 false，观察 cookie 回传；说明为什么生产必须恢复 true。
*/
