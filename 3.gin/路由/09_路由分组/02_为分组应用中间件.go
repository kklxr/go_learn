/*
本节：路由分组（给分组应用中间件）

学什么
  同一前缀拆成两组：公共组不挂中间件，私有组 Use 鉴权中间件。

语法
  public := router.Group("/api")
  public.GET("/health", healthCheck)          // /api/health，无鉴权

  private := router.Group("/api")
  private.Use(AuthRequired())                 // 只作用于该组
  private.GET("/profile", getProfile)         // /api/profile，走中间件

  // 中间件签名
  func AuthRequired() gin.HandlerFunc {
      return func(c *gin.Context) { c.Next() }
  }

掌握
  1. Use 挂在 RouterGroup 上，只影响该组及其后注册的路由
  2. 两个 Group("/api") 是两组，中间件不会串到 public
  3. 中间件必须返回 gin.HandlerFunc，内部调 c.Next() 才进入后续处理

关键点
  - 本例 AuthRequired 只是占位，不会真正拦截未登录请求
  - 也可以写成 router.Group("/api", AuthRequired())，效果等同 Use

对照：https://gin-gonic.com/zh-cn/docs/routing/grouping-routes/
*/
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
