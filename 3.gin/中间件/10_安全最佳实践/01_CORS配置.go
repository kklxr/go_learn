// 官方标题：安全最佳实践（CORS 配置）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：只允许可信前端来源跨域访问 API。
// 前置知识：了解浏览器同源策略、Origin 和预检 OPTIONS 请求。
// 易错点：绝不能把 AllowOrigins: []string{"*"} 与 AllowCredentials: true 同时使用。
//
// 官方讲解重述：CORS 决定哪些外部域可从浏览器读取 API 响应。配置过宽可能让恶意网站借用
// 已登录用户的 cookie 发起认证请求。官方建议使用经过测试的 gin-contrib/cors。
// 【新手理解】CORS 是浏览器执行的“前端来源白名单”，不是服务器认证或防火墙。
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
