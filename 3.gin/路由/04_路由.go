/*
本节：路由（最小注册流程）

学什么
  一条路由 = 方法 + 路径 + 处理函数；引擎创建后注册，再 Run 监听。

语法
  router := gin.Default()
  router.GET("/hello", func(c *gin.Context) {
      c.String(http.StatusOK, "Hello, World!")
  })
  router.POST("/users", func(c *gin.Context) {
      name := c.PostForm("name")
      c.JSON(http.StatusCreated, gin.H{"user": name})
  })
  router.Run(":8080")

掌握
  1. gin.Default() 创建带 Logger + Recovery 的引擎
  2. 注册三要素：METHOD、path、HandlerFunc
  3. c.String / c.JSON 写响应；c.PostForm 读表单字段

关键点
  - 方法和路径共同决定路由，只对路径、方法错了仍是 404
  - Run 默认 :8080，也可用 PORT 环境变量

对照：https://gin-gonic.com/zh-cn/docs/routing/index/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func hello(c *gin.Context)  {
	c.String(http.StatusOK, "Hello, World!")
}
func users(c *gin.Context)  {
	name := c.PostForm("name")
	c.JSON(http.StatusCreated, gin.H{"user": name})
}
func main() {
	router := gin.Default()

	router.GET("/hello", hello)

	router.POST("/users", users)

	router.Run(":8080")
}

/*
测试：curl http://localhost:8080/hello；curl -X POST http://localhost:8080/users -d "name=Alice"
预期：200 Hello, World!；201 {"user":"Alice"}。
常见失败：404 表示方法或路径不匹配；端口占用会导致启动失败。
小练习：增加一个 DELETE 路由。
*/
