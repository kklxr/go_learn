/*
本节：基于 Cookie 的会话

学什么
  用 sessions.Sessions 中间件跨请求存取值，完成登录/资料/退出。

语法
  store := cookie.NewStore([]byte("your-secret-key"))
  r.Use(sessions.Sessions("mysession", store))
  session := sessions.Default(c)
  session.Set("user", "john")
  user := session.Get("user")
  session.Clear()
  session.Save()

掌握
  1. 先 NewStore 再 Use(Sessions(名称, store))
  2. 处理函数里 Default(c) 拿到当前会话
  3. Set/Clear 后必须 Save 才会写入响应 cookie

关键点
  - 不 Save，下次请求 Get 仍是旧值
  - Get 未登录时返回 nil，要先判空再当字符串用

对照：https://gin-gonic.com/zh-cn/docs/middleware/session-management/
*/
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
