/*
本节：闭包模式

学什么
  外层函数收 *sql.DB，返回 gin.HandlerFunc，注册时把依赖传进去。

语法
  func GetUserHandler(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
      id := c.Param("id")
      db.QueryRowContext(c.Request.Context(), "SELECT name FROM users WHERE id = $1", id)
    }
  }
  r.GET("/users/:id", GetUserHandler(db))

掌握
  1. 处理函数工厂：依赖在参数里，不塞进 Context
  2. 路由注册写 GetUserHandler(db)，不是 GetUserHandler
  3. 查库用 c.Request.Context()，请求取消时跟着取消

关键点
  - 漏掉工厂调用、直接把 GetUserHandler 当 HandlerFunc 会编译失败
  - sql.Open 成功不代表能连上，Ping 失败本例返回 503

对照：https://gin-gonic.com/zh-cn/docs/middleware/dependency-injection/
*/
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
