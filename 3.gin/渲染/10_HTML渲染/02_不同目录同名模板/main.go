package main

/*
官方标题：HTML 渲染（在不同目录中使用同名模板）
来源：https://gin-gonic.com/zh-cn/docs/rendering/html-rendering/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：用 define 的相对路径名称区分同名模板。
前置知识：模板 define/end、递归 glob。
易错点：必须用 {{ define "posts/index.tmpl" }} 包裹；只写 index.tmpl 会发生命名冲突。

官方讲解重述：LoadHTMLGlob 使用递归通配模式加载 templates 的子目录模板，通过相对路径模板名分别渲染 posts 和 users 页面。
【新手理解】文件都叫 index.tmpl，目录路径就是它们的“姓”，可避免撞名。
*/

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.LoadHTMLGlob("templates/**/*")
	router.GET("/posts/index", func(c *gin.Context) {
		c.HTML(http.StatusOK, "posts/index.tmpl", gin.H{"title": "Posts"})
	})
	router.GET("/users/index", func(c *gin.Context) {
		c.HTML(http.StatusOK, "users/index.tmpl", gin.H{"title": "Users"})
	})
	router.Run(":8080")
}

/*
测试：cd 3.gin/渲染/10_HTML渲染/02_不同目录同名模板 && go run .
浏览器：http://localhost:8080/posts/index 和 http://localhost:8080/users/index
预期：均为 200，分别显示 Posts/Users 及对应模板路径。
常见失败：漏写 define/end 时 Gin 不能按相对路径正确找到模板。
小练习：增加 products/index.tmpl 与路由。
官方内容核对：完整 main、官方警告、posts/users 两份模板均已落地。
*/
