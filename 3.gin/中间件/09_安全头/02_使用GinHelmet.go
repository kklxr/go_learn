// 官方标题：安全头（可选方案：gin-helmet）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/security-headers/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：使用第三方 gin-helmet 统一添加默认安全头。
// 前置知识：了解 Go module 第三方依赖和中间件 Use。
// 易错点：本示例额外依赖 github.com/danielkov/gin-helmet/ginhelmet；默认配置仍需按业务审查，不能盲目照搬到生产。
//
// 官方讲解重述：除了手动设置每个响应头，也可使用 gin-helmet 提供的默认安全头集合。
// 【为什么】封装库减少遗漏，但安全策略（尤其 CSP）仍必须匹配你的资源来源。
package main

import (
	"github.com/danielkov/gin-helmet/ginhelmet"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// 使用默认安全响应头。
	r.Use(ginhelmet.Default())

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Hello, World!"})
	})

	r.Run()
}

/*
官方安装命令：
  go get github.com/danielkov/gin-helmet/ginhelmet
运行与测试：
  go run 02_使用GinHelmet.go
  curl -i http://localhost:8080/

预期：HTTP 200，JSON 为 {"message":"Hello, World!"}，响应中包含 gin-helmet 设置的安全头。
常见失败：未添加 gin-helmet 依赖会报 no required module provides package；本任务按要求未修改 go.mod。
小练习：对比本文件和 01_手动设置安全头.go 的响应头差异。
*/
