// Package router 注册所有 HTTP 路由。本阶段核心：公开读 + 鉴权写。
package router

import (
	"go_learn/jwt/internal/auth"
	"go_learn/jwt/internal/handler"
	"go_learn/jwt/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Setup 创建 Gin 引擎。jwtMgr 用于鉴权中间件，写接口挂在 AuthRequired 组上。
func Setup(
	jwtMgr *auth.Manager,
	authH *handler.AuthHandler,
	userH *handler.UserHandler,
	articleH *handler.ArticleHandler,
	todoH *handler.TodoHandler,
) *gin.Engine {
	r := gin.Default()
	r.Use(handler.ErrorHandler())

	r.GET("/health", handler.Health)

	api := r.Group("/api/v1")
	registerAuthRoutes(api, jwtMgr, authH)
	registerUserRoutes(api, jwtMgr, userH, articleH)
	registerArticleRoutes(api, jwtMgr, articleH)
	registerTodoRoutes(api, jwtMgr, todoH)

	return r
}

func registerAuthRoutes(api *gin.RouterGroup, jwtMgr *auth.Manager, h *handler.AuthHandler) {
	authGroup := api.Group("/auth")
	{
		authGroup.POST("/register", h.Register)
		authGroup.POST("/login", h.Login)
		authGroup.POST("/refresh", h.Refresh)
		// /me 必须带 Access Token，用来验证中间件是否把 uid 放进了 Context。
		authGroup.GET("/me", middleware.AuthRequired(jwtMgr), h.Me)
	}
}

func registerUserRoutes(api *gin.RouterGroup, jwtMgr *auth.Manager, h *handler.UserHandler, articleH *handler.ArticleHandler) {
	users := api.Group("/users")
	{
		users.GET("", h.List)
		users.GET("/:id", h.Get)
		users.GET("/:id/articles", articleH.ListByUser)

		// 改自己的资料 / 删自己的号，必须登录且 Service 再校验 id == actorID。
		protected := users.Group("", middleware.AuthRequired(jwtMgr))
		{
			protected.PUT("/:id", h.Update)
			protected.DELETE("/:id", h.Delete)
		}
	}
}

func registerArticleRoutes(api *gin.RouterGroup, jwtMgr *auth.Manager, h *handler.ArticleHandler) {
	articles := api.Group("/articles")
	{
		articles.GET("", h.List)
		articles.GET("/:id", h.Get)

		protected := articles.Group("", middleware.AuthRequired(jwtMgr))
		{
			protected.POST("", h.Create)
			protected.PUT("/:id", h.Update)
			protected.DELETE("/:id", h.Delete)
		}
	}
}

func registerTodoRoutes(api *gin.RouterGroup, jwtMgr *auth.Manager, h *handler.TodoHandler) {
	todos := api.Group("/todos")
	{
		todos.GET("", h.List)
		todos.GET("/:id", h.Get)

		protected := todos.Group("", middleware.AuthRequired(jwtMgr))
		{
			protected.POST("", h.Create)
			protected.PUT("/:id", h.Update)
			protected.PATCH("/:id/done", h.SetDone)
			protected.DELETE("/:id", h.Delete)
		}
	}
}
