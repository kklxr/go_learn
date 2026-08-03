// 官方标题：安全最佳实践（CSRF 保护）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：为依赖 cookie 认证的状态变更请求添加 CSRF 令牌校验。
// 前置知识：了解 cookie 会被浏览器自动携带，以及 GET/POST 的区别。
// 易错点：会话密钥和 CSRF 密钥必须来自安全配置；POST 时必须携带中间件要求的令牌。
//
// 官方文档已知问题：截至同步日期，官网引用的 github.com/gin-contrib/csrf 仓库不存在，
// 因此下面的官方代码无法下载该依赖。这里仍原样保留官方 API，便于对照文档，不伪造替代实现。
//
// 官方讲解重述：CSRF 利用浏览器自动携带 cookie 的行为，诱导已登录用户发出非本人意愿的请求。
// 依赖 cookie 的 POST/PUT/DELETE 端点需要令牌保护；仅使用 Authorization Bearer 的 API 通常不受此攻击。
package main

import (
	"github.com/gin-contrib/csrf"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	store := cookie.NewStore([]byte("session-secret"))
	r.Use(sessions.Sessions("mysession", store))

	r.Use(csrf.Middleware(csrf.Options{
		Secret: "csrf-token-secret",
		ErrorFunc: func(c *gin.Context) {
			c.String(403, "CSRF token mismatch")
			c.Abort()
		},
	}))

	r.GET("/form", func(c *gin.Context) {
		token := csrf.GetToken(c)
		c.JSON(200, gin.H{"csrf_token": token})
	})

	r.POST("/form", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "submitted"})
	})

	r.Run()
}

/*
测试（当前会在依赖下载阶段失败，以下命令保留用于官网仓库恢复后验证）：
  go run 02_CSRF保护.go
  curl -i -c cookies.txt http://localhost:8080/form
  curl -i -b cookies.txt -X POST http://localhost:8080/form

预期：GET 返回 200 和 csrf_token；没有提交令牌的 POST 返回 403、CSRF token mismatch。
常见失败：当前首先会遇到 github.com/gin-contrib/csrf 仓库不存在；仓库恢复后，还要注意令牌必须对应同一会话 cookie。
小练习：解释为什么只使用 Authorization Bearer 头的 API 通常不需要 CSRF 令牌。
官方内容核对：官网 CSRF 代码、cookie 会话、错误处理、两条安全说明均已保留。
*/
