package main

/*
官方标题：HTML 渲染（基础渲染）
来源：https://gin-gonic.com/zh-cn/docs/rendering/html-rendering/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：用 LoadHTMLGlob 加载模板，再用 c.HTML 注入动态数据。
前置知识：Go 模板的 {{ .字段 }}、相对路径。
易错点：必须从本示例目录运行；模板名 index.tmpl 必须与 c.HTML 第二个参数一致。

官方讲解重述：Gin 使用标准库 html/template。LoadHTMLGlob 按通配符加载文件，LoadHTMLFiles 可逐个列出文件。
【新手理解】模板是 HTML 骨架，gin.H 是页面数据，c.HTML 把二者合成最终响应。
*/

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
