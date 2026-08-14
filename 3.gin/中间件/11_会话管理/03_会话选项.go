/*
本节：会话选项

学什么
  用 session.Options 配置 cookie 的 Path、MaxAge 和安全属性。

语法
  session := sessions.Default(c)
  session.Options(sessions.Options{
    Path:     "/",
    MaxAge:   3600,
    HttpOnly: true,
    Secure:   true,
    SameSite: http.SameSiteLaxMode,
  })
  session.Save()

掌握
  1. Options 改的是本次要写出的 cookie 属性
  2. MaxAge 单位秒；要触发写 cookie 仍需 Set + Save
  3. SameSite 用 net/http 的 SameSiteLaxMode 等常量

关键点
  - Secure: true 时纯 HTTP 客户端不会回传该 cookie
  - 只改 Options 不 Set/Save，响应里可能没有 Set-Cookie

对照：https://gin-gonic.com/zh-cn/docs/middleware/session-management/
*/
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
