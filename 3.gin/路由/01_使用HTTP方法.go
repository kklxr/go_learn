// 官方标题：使用 HTTP 方法
// 来源：https://gin-gonic.com/zh-cn/docs/routing/http-method/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：理解 HTTP 方法与 Gin 路由注册方法的一一对应关系。
// 前置知识：HTTP 请求由“方法 + URL”共同确定。
// 易错点：HEAD 不返回响应体；请求方法不匹配时即使路径相同也会 404。
// 官方讲解重述：GET 获取、POST 创建、PUT 替换、PATCH 局部更新、DELETE 删除，
// HEAD 只请求响应头，OPTIONS 描述通信选项。【新手理解】URL 是地址，方法是动作。
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func getting(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"method": "GET"}) }
func posting(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"method": "POST"}) }
func putting(c *gin.Context)  { c.JSON(http.StatusOK, gin.H{"method": "PUT"}) }
func deleting(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"method": "DELETE"}) }
func patching(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"method": "PATCH"}) }
func head(c *gin.Context)     { c.Status(http.StatusOK) }
func options(c *gin.Context)  { c.Status(http.StatusOK) }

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
