/*
本节：路由分组（基本分组）

学什么
  用 Group 抽出共享 URL 前缀，组上注册的路径会自动拼接。

语法
  v1 := router.Group("/v1")
  v1.POST("/login", loginEndpoint)   // 实际路径 /v1/login
  v2 := router.Group("/v2")
  v2.POST("/login", loginEndpoint)   // 实际路径 /v2/login

掌握
  1. Group 返回 *gin.RouterGroup，注册方法与 Engine 相同（GET/POST/...）
  2. 最终路径 = 组前缀 + 注册路径
  3. 同一套 handler 可以挂到不同前缀上（本例 v1/v2 共用 loginEndpoint）

关键点
  - Group 只是组织路径，不等于鉴权；要鉴权看下一节 Use
  - 组路径写成 /v1，子路径写成 /login，不要漏或重复斜杠导致 404

对照：https://gin-gonic.com/zh-cn/docs/routing/grouping-routes/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func loginEndpoint(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": "login"})
}

func submitEndpoint(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": "submit"})
}

func readEndpoint(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"action": "read"})
}

func main() {
	router := gin.Default()
	v3 :=router.Group("/v3")
	v3.POST("/login", loginEndpoint)
	v3.POST("/submit", submitEndpoint)
	v3.POST("/read", readEndpoint)

	// 简单分组：v1
	{
		v1 := router.Group("/v1")
		v1.POST("/login", loginEndpoint)
		v1.POST("/submit", submitEndpoint)
		v1.POST("/read", readEndpoint)
	}

	// 简单分组：v2
	{
		v2 := router.Group("/v2")
		v2.POST("/login", loginEndpoint)
		v2.POST("/submit", submitEndpoint)
		v2.POST("/read", readEndpoint)
	}

	router.Run(":8080")
}

/*
测试：分别 POST /v1/login 与 /v2/login，预期 200 和 action=login。
常见失败：404 表示方法或路径不匹配；端口占用会导致启动失败。
小练习：增加 /v1/read。
*/
