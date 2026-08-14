/*
本节：路由分组（嵌套分组）

学什么
  在 Group 上再 Group，每一级继承父前缀，拼出多级路径。

语法
  api := router.Group("/api")
  v1 := api.Group("/v1")
  users := v1.Group("/users")
  users.GET("/", listUsers)       // /api/v1/users/
  users.GET("/:id", getUser)      // /api/v1/users/:id

掌握
  1. 最终路径 = 各级前缀按声明顺序拼接
  2. 子组仍是 *gin.RouterGroup，可继续嵌套或 Use 中间件
  3. :id 路径参数在最内层注册，用 c.Param("id") 读取

关键点
  - 漏写某一级前缀，路径就会少一段，表现为 404
  - GET "/" 在组 /users 上是 /users/，没有尾斜杠的 /users 不一定匹配

对照：https://gin-gonic.com/zh-cn/docs/routing/grouping-routes/
*/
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
