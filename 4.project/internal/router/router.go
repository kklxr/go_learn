// Package router 注册所有 HTTP 路由，对齐 3.gin 基于资源的路由组织方式。
package router

import (
	"go_learn/project/internal/handler"

	"github.com/gin-gonic/gin"
)

// Setup 创建 Gin 引擎并挂载 /api/v1 下的资源路由。
func Setup(userH *handler.UserHandler, articleH *handler.ArticleHandler, todoH *handler.TodoHandler) *gin.Engine {
	r := gin.Default()
	r.Use(handler.ErrorHandler())

	r.GET("/health", handler.Health)

	api := r.Group("/api/v1")
	registerUserRoutes(api, userH, articleH)
	registerArticleRoutes(api, articleH)
	registerTodoRoutes(api, todoH)

	return r
}

func registerUserRoutes(api *gin.RouterGroup, h *handler.UserHandler, articleH *handler.ArticleHandler) {
	users := api.Group("/users")
	{
		users.GET("", h.List)
		users.POST("", h.Create)
		users.GET("/:id", h.Get)
		users.PUT("/:id", h.Update)
		users.DELETE("/:id", h.Delete)
		// 嵌套资源：某用户的文章列表
		users.GET("/:id/articles", articleH.ListByUser)
	}
}

func registerArticleRoutes(api *gin.RouterGroup, h *handler.ArticleHandler) {
	articles := api.Group("/articles")
	{
		articles.GET("", h.List)
		articles.POST("", h.Create)
		articles.GET("/:id", h.Get)
		articles.PUT("/:id", h.Update)
		articles.DELETE("/:id", h.Delete)
	}
}

func registerTodoRoutes(api *gin.RouterGroup, h *handler.TodoHandler) {
	todos := api.Group("/todos")
	{
		todos.GET("", h.List)
		todos.POST("", h.Create)
		todos.GET("/:id", h.Get)
		todos.PUT("/:id", h.Update)
		todos.PATCH("/:id/done", h.SetDone)
		todos.DELETE("/:id", h.Delete)
	}
}
