/*
本节：HTML 渲染（不同目录同名模板）

学什么
  递归加载子目录模板，用相对路径名区分同名 index.tmpl。

语法
  router.LoadHTMLGlob("templates/**/*")
  c.HTML(http.StatusOK, "posts/index.tmpl", gin.H{"title": "Posts"})
  c.HTML(http.StatusOK, "users/index.tmpl", gin.H{"title": "Users"})

掌握
  1. **/* 递归匹配子目录
  2. 模板文件须用 {{ define "posts/index.tmpl" }} 包住
  3. c.HTML 的名字必须是这条相对路径名

关键点
  - 只写 index.tmpl 会命名冲突
  - 漏写 define/end 时 Gin 找不到相对路径名

对照：https://gin-gonic.com/zh-cn/docs/rendering/html-rendering/
*/
package main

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
