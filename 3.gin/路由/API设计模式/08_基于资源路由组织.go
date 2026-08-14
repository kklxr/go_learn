/*
本节：基于资源的路由组织

学什么
  每个资源一个 RegisterXxxRoutes(rg *gin.RouterGroup)，在组上挂自己的 CRUD。

语法
  func RegisterUserRoutes(rg *gin.RouterGroup) {
      users := rg.Group("/users")
      users.GET("/", listUsers)
      users.POST("/", createUser)
      users.GET("/:id", getUser)
      users.PUT("/:id", updateUser)
      users.DELETE("/:id", deleteUser)
  }
  api := r.Group("/api/v1")
  RegisterUserRoutes(api)    // /api/v1/users/...
  RegisterOrderRoutes(api)

掌握
  1. 注册函数吃 *gin.RouterGroup，不直接碰 Engine，方便嵌套版本前缀
  2. 资源内部再 Group("/users")，CRUD 方法集中在一处
  3. main 只负责建组并调用各 Register，不堆具体路径

关键点
  - 实际项目应按资源拆文件，本例为演示写在同一个 main
  - DELETE 本例用 c.Status(204) 无响应体，和其他 JSON 接口不一样

对照：https://gin-gonic.com/zh-cn/docs/routing/api-design/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// RegisterUserRoutes 注册所有 /users 端点。
func RegisterUserRoutes(rg *gin.RouterGroup) {
	users := rg.Group("/users")
	{
		users.GET("/", listUsers)
		users.POST("/", createUser)
		users.GET("/:id", getUser)
		users.PUT("/:id", updateUser)
		users.DELETE("/:id", deleteUser)
	}
}

// RegisterOrderRoutes 注册所有 /orders 端点。
func RegisterOrderRoutes(rg *gin.RouterGroup) {
	orders := rg.Group("/orders")
	{
		orders.GET("/", listOrders)
		orders.POST("/", createOrder)
		orders.GET("/:id", getOrder)
	}
}

func listUsers(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"action": "list_users"}) }
func createUser(c *gin.Context) { c.JSON(http.StatusCreated, gin.H{"action": "create_user"}) }
func getUser(c *gin.Context)    { c.JSON(http.StatusOK, gin.H{"action": "get_user"}) }
func updateUser(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"action": "update_user"}) }
func deleteUser(c *gin.Context) { c.Status(http.StatusNoContent) }

func listOrders(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"action": "list_orders"}) }
func createOrder(c *gin.Context) { c.JSON(http.StatusCreated, gin.H{"action": "create_order"}) }
func getOrder(c *gin.Context)    { c.JSON(http.StatusOK, gin.H{"action": "get_order"}) }

func main() {
	r := gin.Default()

	api := r.Group("/api/v1")
	RegisterUserRoutes(api)
	RegisterOrderRoutes(api)

	r.Run(":8080")
}

/*
官网本页未提供 curl；以下是按官方路由的学习验证：
curl http://localhost:8080/api/v1/users/；curl -X POST http://localhost:8080/api/v1/orders/，预期 200 list_users 与 201 create_order。
常见失败：同时只能运行本目录一个 main 文件。
小练习：为非法输入补充校验。
*/
