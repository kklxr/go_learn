/*
本节：CORS 配置

学什么
  用 gin-contrib/cors 的 cors.New 给引擎挂跨域中间件。

语法
  r.Use(cors.New(cors.Config{
    AllowOrigins:     []string{"https://example.com"},
    AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
    AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
    AllowCredentials: true,
    MaxAge:           12 * time.Hour,
  }))

掌握
  1. cors.Config 配置来源、方法、请求头白名单
  2. AllowCredentials 为 true 时不能把 AllowOrigins 写成 *
  3. Use 挂在业务路由之前

关键点
  - AllowOrigins: {"*"} 与 AllowCredentials: true 不能同时用
  - 漏挂 cors 中间件时，浏览器跨域读不到响应

对照：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
*/
package main

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"https://example.com"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/api/data", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ok"})
	})

	r.Run()
}

/*
测试（官网未给 curl，按官方配置补充）：
  go run 01_CORS配置.go
  curl -i -H "Origin: https://example.com" http://localhost:8080/api/data
  curl -i -H "Origin: https://evil.example" http://localhost:8080/api/data

预期：两次业务响应均可为 200，但只有允许来源获得 Access-Control-Allow-Origin，浏览器才允许前端读取。
常见失败：把 CORS 误当认证；非浏览器客户端并不受浏览器同源策略约束。
小练习：用 OPTIONS 请求模拟预检，并查看允许的方法和请求头。
*/
