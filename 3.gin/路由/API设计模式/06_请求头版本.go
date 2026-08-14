/*
本节：请求头版本

学什么
  中间件读 Accept-Version 头，写入 Context，同一条路由按版本切换响应。

语法
  version := c.GetHeader("Accept-Version")
  if version == "" { version = "v1" }
  c.Set("api_version", version)
  c.Next()
  // 处理函数里：
  version := c.GetString("api_version")

掌握
  1. GetHeader 读请求头；空则默认 v1
  2. c.Set / c.GetString 在中间件和 handler 之间传值
  3. r.Use(VersionMiddleware()) 全局生效，路由仍是 /api/users

关键点
  - URL 更干净，但客户端必须带 Accept-Version，否则永远走 v1
  - 同一路径多版本靠 switch，不要再注册第二条同方法同路径的路由

对照：https://gin-gonic.com/zh-cn/docs/routing/api-design/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// VersionMiddleware 从 Accept-Version 请求头读取 API 版本。
func VersionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		version := c.GetHeader("Accept-Version")
		if version == "" {
			version = "v1" // 默认版本
		}
		c.Set("api_version", version)
		c.Next()
	}
}

func main() {
	r := gin.Default()

	r.Use(VersionMiddleware())

	r.GET("/api/users", func(c *gin.Context) {
		version := c.GetString("api_version")

		switch version {
		case "v2":
			c.JSON(http.StatusOK, gin.H{"version": "v2", "data": []gin.H{}})
		default:
			c.JSON(http.StatusOK, gin.H{"version": "v1", "users": []string{}})
		}
	})

	r.Run(":8080")
}

/*
官网本页未提供 curl；以下是按官方路由的学习验证：
curl http://localhost:8080/api/users；curl -H `"Accept-Version: v2`" http://localhost:8080/api/users，预期 v1/v2。
常见失败：同时只能运行本目录一个 main 文件。
小练习：为非法输入补充校验。
*/
