// 官方标题：依赖注入模式（基于结构体的处理函数）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/dependency-injection/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：把共享依赖放入 App 结构体，并将方法直接注册为 Gin 处理函数。
// 前置知识：了解 Go 方法、结构体指针、slog 和 database/sql。
// 易错点：不要每个请求创建数据库连接；结构体应在启动时构造并复用。示例 DSN 和表结构需自行准备。
//
// 官方讲解重述：依赖较多时，将数据库、日志器等集中到 App，相关处理函数作为 App 方法组织。
// 它保持编译时类型安全，比把任意值塞进 gin.Context 更适合中大型应用。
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
