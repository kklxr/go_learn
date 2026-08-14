/*
本节：HTML 渲染（基础渲染）

学什么
  用 LoadHTMLGlob 加载模板，再用 c.HTML 把 gin.H 注入页面。

语法
  router.LoadHTMLGlob("templates/*")
  // router.LoadHTMLFiles("templates/template1.html", "templates/template2.html")
  c.HTML(http.StatusOK, "index.tmpl", gin.H{"title": "Main website"})

掌握
  1. LoadHTMLGlob 按通配符加载；LoadHTMLFiles 逐个列出
  2. c.HTML 第二个参数是模板名，必须和文件/define 名一致
  3. 第三个参数是模板数据，常用 gin.H

关键点
  - 相对路径相对工作目录，必须从本示例目录启动
  - 模板名写错会 500，不是 404

对照：https://gin-gonic.com/zh-cn/docs/rendering/html-rendering/
*/
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.LoadHTMLGlob("templates/*")
	// 也可以逐个加载：router.LoadHTMLFiles("templates/template1.html", "templates/template2.html")
	router.GET("/index", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.tmpl", gin.H{"title": "Main website"})
	})
	router.Run(":8080")
}

/*
测试：cd 3.gin/渲染/10_HTML渲染/01_基础渲染 && go run .
浏览器：http://localhost:8080/index
预期：200，页面显示 Main website。
常见失败：从其他目录启动导致 templates/* 匹配不到文件。
小练习：新增 subtitle 数据并在模板展示。
官方内容核对：基础 main、LoadHTMLFiles 备选注释及 index.tmpl 均已落地。
*/
