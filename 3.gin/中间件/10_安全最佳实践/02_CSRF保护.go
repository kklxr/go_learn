/*
本节：CSRF 保护

学什么
  先挂 sessions，再用 csrf.Middleware 校验状态变更请求。

语法
  store := cookie.NewStore([]byte("session-secret"))
  r.Use(sessions.Sessions("mysession", store))
  r.Use(csrf.Middleware(csrf.Options{
    Secret: "csrf-token-secret",
    ErrorFunc: func(c *gin.Context) { c.String(403, "CSRF token mismatch"); c.Abort() },
  }))
  token := csrf.GetToken(c)

掌握
  1. CSRF 中间件依赖同一套 session cookie
  2. GET 用 GetToken 取令牌，POST 必须带上
  3. 校验失败走 ErrorFunc，里面要 Abort

关键点
  - 不带令牌的 POST 会 403，处理函数不会执行
  - 当前 github.com/gin-contrib/csrf 仓库可能不存在，对照文档即可

对照：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
*/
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
