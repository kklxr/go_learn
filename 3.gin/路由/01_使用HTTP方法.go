/*
本节：使用 HTTP 方法

学什么
  用 router.METHOD(path, handler) 按 HTTP 动词注册路由。

语法
  router := gin.Default()
  router.GET("/someGet", getting)
  router.POST("/somePost", posting)
  router.PUT("/somePut", putting)
  router.PATCH("/somePatch", patching)
  router.DELETE("/someDelete", deleting)
  router.HEAD("/someHead", head)
  router.OPTIONS("/someOptions", options)
  // handler 签名：func(c *gin.Context)

掌握
  1. 七种注册方法与 HTTP 动词一一对应
  2. 处理函数必须是 gin.HandlerFunc，即 func(*gin.Context)
  3. 同一路径 + 不同方法 = 不同路由

关键点
  - 方法不匹配会 404（不是 405），即使路径写对了
  - HEAD 处理函数只写状态码，不要写响应体

对照：https://gin-gonic.com/zh-cn/docs/routing/http-method/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func getting(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"method": "GET"}) }
func posting(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"method": "POST"}) }
func putting(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"method": "PUT"}) }
func deleting(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"method": "DELETE"}) }
func patching(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"method": "PATCH"}) }
func head(c *gin.Context)     { c.Status(http.StatusOK) }
func options(c *gin.Context)  { c.Status(http.StatusOK) }
func health(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }

func main() {
	// 创建带默认中间件的 Gin 路由器：日志和 Recovery（无崩溃）中间件。
	router := gin.Default()

	router.GET("/someGet", getting)
	router.POST("/somePost", posting)
	router.PUT("/somePut", putting)
	router.DELETE("/someDelete", deleting)
	router.PATCH("/somePatch", patching)
	router.HEAD("/someHead", head)
	router.OPTIONS("/someOptions", options)
	router.GET("/health", health)
	// 默认监听 :8080，除非定义了 PORT 环境变量。
	router.Run()
	// router.Run(":3000") // 使用硬编码端口。
}

/*
官方测试：分别 curl -X GET/POST/PUT/DELETE/PATCH 对应的 /someXxx 路由；
curl -I http://localhost:8080/someHead
curl -X OPTIONS http://localhost:8080/someOptions
预期：状态码均为 200；前五项返回对应 method JSON，HEAD 无响应体。
常见失败：方法或路径写错会 404；端口被占用会启动失败。
小练习：增加 GET /health 并返回 {"status":"ok"}。
*/
