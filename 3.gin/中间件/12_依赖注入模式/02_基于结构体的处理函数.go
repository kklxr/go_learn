/*
本节：基于结构体的处理函数

学什么
  把 DB/Logger 放进 App，方法直接当 gin.HandlerFunc 注册。

语法
  type App struct { DB *sql.DB; Logger *slog.Logger }
  func (a *App) GetUser(c *gin.Context) { ... }
  r.GET("/users/:id", app.GetUser)
  r.POST("/users", app.CreateUser)
  c.ShouldBindJSON(&input)

掌握
  1. 方法签名是 func(*gin.Context)，可直接注册
  2. 依赖从 a.DB / a.Logger 取，不从 Context 断言
  3. App 在启动时构造一次，不要每个请求 new

关键点
  - 必须注册已构造的 app.GetUser，不要对 nil 接收者调方法
  - ShouldBindJSON 失败要自己写 400

对照：https://gin-gonic.com/zh-cn/docs/middleware/dependency-injection/
*/
package main

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

type App struct {
	DB     *sql.DB
	Logger *slog.Logger
}

func (a *App) GetUser(c *gin.Context) {
	id := c.Param("id")
	var name string
	err := a.DB.QueryRowContext(c.Request.Context(), "SELECT name FROM users WHERE id = $1", id).Scan(&name)
	if err != nil {
		a.Logger.Error("user not found", slog.String("id", id), slog.String("error", err.Error()))
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id, "name": name})
}

func (a *App) CreateUser(c *gin.Context) {
	var input struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := a.DB.ExecContext(c.Request.Context(), "INSERT INTO users (name) VALUES ($1)", input.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"name": input.Name})
}

func main() {
	db, err := sql.Open("postgres", "postgres://user:pass@localhost/dbname?sslmode=disable")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	app := &App{
		DB:     db,
		Logger: slog.Default(),
	}

	r := gin.Default()
	r.GET("/users/:id", app.GetUser)
	r.POST("/users", app.CreateUser)
	r.Run(":8080")
}

/*
测试（需准备 PostgreSQL 与 users 表）：
  go run 02_基于结构体的处理函数.go
  curl -i -X POST -H "Content-Type: application/json" -d '{"name":"Alice"}' http://localhost:8080/users
  curl -i http://localhost:8080/users/1

预期：创建成功为 201；查询成功为 200 并包含 id、name。空 name 为 400。
常见失败：表的 id 生成规则或字段与 SQL 不匹配会返回 500。
小练习：再向 App 注入配置结构体，并添加一个输出环境名称的健康检查路由。
*/
