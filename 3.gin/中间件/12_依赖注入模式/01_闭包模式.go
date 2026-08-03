// 官方标题：依赖注入模式（闭包模式）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/dependency-injection/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：通过返回 gin.HandlerFunc 的闭包把数据库依赖显式传给处理函数。
// 前置知识：了解闭包、database/sql、PostgreSQL 驱动和请求上下文。
// 易错点：示例 DSN 是占位值；sql.Open 通常只初始化句柄，实际连接错误常在 Ping 或查询时出现。
//
// 官方讲解重述：闭包是最符合 Go 习惯的依赖注入方式，处理函数签名清楚表达自己依赖 *sql.DB，
// 具有编译时类型安全并易于替换测试数据库，适合中小型应用和少量依赖。
// 【为什么】QueryRowContext 使用 c.Request.Context，可在客户端断开时取消数据库操作。
package main

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func PingHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := db.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "database unreachable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}

func GetUserHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var name string
		err := db.QueryRowContext(c.Request.Context(), "SELECT name FROM users WHERE id = $1", id).Scan(&name)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"name": name})
	}
}

func main() {
	db, err := sql.Open("postgres", "postgres://user:pass@localhost/dbname?sslmode=disable")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	r := gin.Default()
	r.GET("/ping", PingHandler(db))
	r.GET("/users/:id", GetUserHandler(db))
	r.Run(":8080")
}

/*
测试（需先准备 PostgreSQL、dbname 数据库和 users 表）：
  go run 01_闭包模式.go
  curl -i http://localhost:8080/ping
  curl -i http://localhost:8080/users/1

预期：数据库可达时 /ping 为 200、{"status":"ok"}；用户存在时 /users/1 返回其 name，否则 404。
常见失败：未安装/启动 PostgreSQL、DSN 未替换或 users 表不存在。
小练习：把 DSN 改从环境变量读取，并在服务启动前调用 db.PingContext。
*/
