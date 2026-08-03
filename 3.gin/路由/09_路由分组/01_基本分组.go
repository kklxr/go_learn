// 官方标题：路由分组：基本分组
// 来源：https://gin-gonic.com/zh-cn/docs/routing/grouping-routes/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：用共享前缀组织路由
// 前置知识：路由注册
// 易错点：分组不等于权限控制
// 官方讲解重述：v1/v2 前缀集中管理版本路由。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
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
