// 官方标题：会话管理（基于 Cookie 的会话）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/session-management/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：使用 gin-contrib/sessions 跨请求保存登录用户，并完成登录、查看资料和退出流程。
// 前置知识：了解 HTTP 无状态、Cookie 以及 curl cookie jar。
// 易错点：每次修改会话后必须 session.Save()；示例密钥仅用于学习，生产环境必须使用强随机密钥并安全保存。
//
// 官方讲解重述：HTTP 请求彼此独立，会话通过 cookie 识别回访用户。最简单的后端把会话数据
// 存在经过签名/加密的 cookie 中，适合小型数据；客户端会在后续请求自动带回 cookie。
// 【新手理解】session.Set 只改内存中的当前会话，Save 才真正把变化写入响应 cookie。
package main

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// 使用密钥创建基于 cookie 的会话存储。
	store := cookie.NewStore([]byte("your-secret-key"))
	r.Use(sessions.Sessions("mysession", store))

	r.GET("/login", func(c *gin.Context) {
		session := sessions.Default(c)
		session.Set("user", "john")
		session.Save()
		c.JSON(http.StatusOK, gin.H{"message": "logged in"})
	})

	r.GET("/profile", func(c *gin.Context) {
		session := sessions.Default(c)
		user := session.Get("user")
		if user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"user": user})
	})

	r.GET("/logout", func(c *gin.Context) {
		session := sessions.Default(c)
		session.Clear()
		session.Save()
		c.JSON(http.StatusOK, gin.H{"message": "logged out"})
	})

	r.Run(":8080")
}

/*
官方安装命令：go get github.com/gin-contrib/sessions
测试（官网未给 curl，按官方三个路由补充）：
  go run 01_基于Cookie的会话.go
  curl -i -c cookie.txt http://localhost:8080/login
  curl -i -b cookie.txt http://localhost:8080/profile
  curl -i -b cookie.txt -c cookie.txt http://localhost:8080/logout
  curl -i -b cookie.txt http://localhost:8080/profile

预期：登录 200；携带 cookie 查看资料为 200 和 john；退出后再次查看为 401。
常见失败：不使用 -b 带回 cookie，每次请求都会像新用户；忽略 Save 的错误会掩盖写会话失败。
小练习：增加访问次数 count，每次 profile 后加一并 Save。
*/
