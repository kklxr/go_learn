/*
本节：使用中间件

学什么
  在全局、分组、单路由三级分别挂中间件。

语法
  router := gin.New()
  router.Use(gin.Logger())
  router.Use(gin.Recovery())
  router.GET("/benchmark", MyBenchLogger(), benchEndpoint)
  authorized := router.Group("/")
  authorized.Use(AuthRequired())
  c.Next() / c.AbortWithStatusJSON(...)

掌握
  1. Use 作用于之后注册的路由；范围越大越先进入、越后退出
  2. GET/POST 等方法可直接接收路由级中间件
  3. 嵌套 Group 继承父组中间件

关键点
  - Use 写在路由之后，已注册路由拿不到这条中间件
  - 认证失败要 AbortWithStatusJSON，不能再 Next

对照：https://gin-gonic.com/zh-cn/docs/middleware/using-middleware/
*/
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// 默认创建一个不带任何中间件的路由器。
	router := gin.New()

	// 全局中间件。
	// 即使设置 GIN_MODE=release，Logger 仍会把日志写入 gin.DefaultWriter。
	// 默认 gin.DefaultWriter = os.Stdout。
	router.Use(gin.Logger())

	// Recovery 会从任何 panic 中恢复；发生 panic 时写入 500。
	router.Use(gin.Recovery())

	// 路由级中间件，可以按需要添加任意多个。
	router.GET("/benchmark", MyBenchLogger(), benchEndpoint)

	// 授权路由组。
	// authorized := router.Group("/", AuthRequired())
	// 与下面两句完全相同：
	authorized := router.Group("/")
	// 分组级中间件：自定义 AuthRequired() 只用于 authorized 组。
	authorized.Use(AuthRequired())
	{
		authorized.POST("/login", loginEndpoint)
		authorized.POST("/submit", submitEndpoint)
		authorized.POST("/read", readEndpoint)

		// 嵌套路由组会继承 authorized 的中间件。
		testing := authorized.Group("testing")
		testing.GET("/analytics", analyticsEndpoint)
	}

	// 监听并服务于 0.0.0.0:8080。
	router.Run(":8080")
}

// 【为便于运行补充】官网示例引用了以下业务函数但未给出实现；这里仅补最小实现。
func MyBenchLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Printf("benchmark: %s", time.Since(start))
	}
}

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}
		c.Next()
	}
}

func benchEndpoint(c *gin.Context)     { c.String(http.StatusOK, "benchmark") }
func loginEndpoint(c *gin.Context)     { c.String(http.StatusOK, "login") }
func submitEndpoint(c *gin.Context)    { c.String(http.StatusOK, "submit") }
func readEndpoint(c *gin.Context)      { c.String(http.StatusOK, "read") }
func analyticsEndpoint(c *gin.Context) { c.String(http.StatusOK, "analytics") }

/*
测试（官网未提供 curl，按官方路由补充）：
  go run 02_使用中间件.go
  curl -i http://localhost:8080/benchmark
  curl -i -X POST http://localhost:8080/login
  curl -i -X POST -H "Authorization: demo" http://localhost:8080/login
  curl -i -H "Authorization: demo" http://localhost:8080/testing/analytics

预期：benchmark 为 200；未带 Authorization 的组内请求为 401；带请求头后为 200。
常见失败：把 Use 写在路由之后，已注册路由可能不会获得预期中间件链。
小练习：给 testing 组再挂一个日志中间件，观察父组与子组的执行顺序。
*/
