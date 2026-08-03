// 官方标题：路由分组：嵌套分组
// 来源：https://gin-gonic.com/zh-cn/docs/routing/grouping-routes/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：组合多级 URL 前缀
// 前置知识：路由分组
// 易错点：每一级继承父级前缀
// 官方讲解重述：最终路径是 /api/v1/users 等，多级分组保持作用域清晰。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// 【为便于运行补充】官网片段省略了四个处理函数。
func listUsers(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"resource": "users"}) }
func getUser(c *gin.Context)   { c.JSON(http.StatusOK, gin.H{"id": c.Param("id")}) }
func listPosts(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"resource": "posts"}) }
func getPost(c *gin.Context)   { c.JSON(http.StatusOK, gin.H{"id": c.Param("id")}) }

func main() {
	router := gin.Default()

	// /api
	api := router.Group("/api")
	{
		// /api/v1
		v1 := api.Group("/v1")
		{
			// /api/v1/users
			users := v1.Group("/users")
			users.GET("/", listUsers)
			users.GET("/:id", getUser)

			// /api/v1/posts
			posts := v1.Group("/posts")
			posts.GET("/", listPosts)
			posts.GET("/:id", getPost)
		}
	}

	router.Run(":8080")
}

/*
测试：GET /api/v1/users/ 与 /api/v1/posts/1，预期 200。
常见失败：404 表示方法或路径不匹配；端口占用会导致启动失败。
小练习：增加 /api/v2。
*/
