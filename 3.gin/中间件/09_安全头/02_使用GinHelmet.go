/*
本节：使用 GinHelmet

学什么
  用 ginhelmet.Default() 一次挂上默认安全头中间件。

语法
  r := gin.Default()
  r.Use(ginhelmet.Default())
  r.GET("/", handler)
  r.Run()

掌握
  1. gin-helmet 是第三方中间件，挂法和官方 Use 一样
  2. Default() 返回 gin.HandlerFunc
  3. 需要先 go get github.com/danielkov/gin-helmet/ginhelmet

关键点
  - 没加依赖会编译失败：no required module provides package
  - Default 写出的头仍要按业务审查，尤其 CSP

对照：https://gin-gonic.com/zh-cn/docs/middleware/security-headers/
*/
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
