// 官方标题：路由分组：应用中间件
// 来源：https://gin-gonic.com/zh-cn/docs/routing/grouping-routes/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：给整组路由应用中间件
// 前置知识：中间件基础
// 易错点：Use 只影响对应组
// 官方讲解重述：Group 可接收中间件，也可在组上调用 Use。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 【为便于运行补充】官网片段省略了三个处理函数。
func healthCheck(c *gin.Context)    { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }
func getProfile(c *gin.Context)     { c.JSON(http.StatusOK, gin.H{"action": "profile"}) }
func updateSettings(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"action": "settings"}) }

// AuthRequired 是认证中间件的占位示例。
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		// ……检查令牌、会话等。
		fmt.Println("AuthRequired")
		c.Next()
	}
}

func main() {
	router := gin.Default()

	// 公共路由——不需要认证
	public := router.Group("/api")
	{
		public.GET("/health", healthCheck)
	}

	// 私有路由——整组应用认证中间件
	private := router.Group("/api")
	private.Use(AuthRequired())
	{
		private.GET("/profile", getProfile)
		private.POST("/settings", updateSettings)
	}

	router.Run(":8080")
}

/*
测试：GET /api/health、GET /api/profile，预期均为 200。
常见失败：占位认证不会真正拦截请求。
小练习：在中间件检查 Authorization。
*/
