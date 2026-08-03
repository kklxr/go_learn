// 官方标题：依赖注入模式（中间件注入）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/dependency-injection/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：用 c.Set/c.MustGet 在请求上下文中共享依赖，并理解其类型安全代价。
// 前置知识：了解 interface/any、类型断言、database/sql 和 c.Next。
// 易错点：键写错、值不存在或类型断言错误都会在运行时 panic；应尽可能优先使用闭包或结构体模式。
//
// 官方讲解重述：当许多处理函数需要相同的横切状态时，中间件可把依赖放入 Context；但它依赖
// 字符串键和运行时类型断言，失去闭包/结构体提供的编译时保障。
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
