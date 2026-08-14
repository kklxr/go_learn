/*
本节：中间件注入

学什么
  中间件 c.Set 放依赖，处理函数 c.MustGet 再取出来。

语法
  func DatabaseMiddleware(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
      c.Set("db", db)
      c.Next()
    }
  }
  db := c.MustGet("db").(*sql.DB)
  r.Use(DatabaseMiddleware(db))

掌握
  1. Set 的键是字符串，Get/MustGet 必须用同一把键
  2. MustGet 返回 any，必须断言成 *sql.DB
  3. Use 要挂在用到 db 的路由之前

关键点
  - 键写错或未 Set，MustGet 会 panic
  - 断言类型不对也会 panic，没有编译期检查

对照：https://gin-gonic.com/zh-cn/docs/middleware/dependency-injection/
*/
package main

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func DatabaseMiddleware(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	}
}

func GetUser(c *gin.Context) {
	db := c.MustGet("db").(*sql.DB)
	// 使用 db……（官网原片段到此为止）。
	_ = db // 【为便于运行补充】避免示例因变量未使用而无法编译。
}

func main() {
	db, _ := sql.Open("postgres", "postgres://user:pass@localhost/dbname?sslmode=disable")

	r := gin.Default()
	r.Use(DatabaseMiddleware(db))
	r.GET("/users/:id", GetUser)
	r.Run(":8080")
}

/*
测试：
  go run 03_中间件注入.go
  curl -i http://localhost:8080/users/1

预期：按官网片段处理函数没有写响应体，Gin 返回 HTTP 200 空响应；重点是 db 已能从 Context 取出。
常见失败：把 c.Set("db", db) 的键改掉但忘记同步 MustGet，运行时会 panic。
小练习：把 GetUser 改为执行 db.Ping，并分别返回 200 或 503。
*/
