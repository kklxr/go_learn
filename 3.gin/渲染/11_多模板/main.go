package main

/*
官方标题：Multitemplate（侧栏中文名：多模板）
来源：https://gin-gonic.com/zh-cn/docs/rendering/multiple-template/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：使用 gin-contrib/multitemplate 为不同页面组合不同模板集。
前置知识：Go HTML 模板、基础模板与页面模板。
易错点：当前官方简体中文页提示“此内容尚不支持你的语言”，代码取自同一路径的官方当前英文页；运行前模块必须包含 gin-contrib/multitemplate。

官方讲解重述：Gin 默认只使用一个 html.Template；multitemplate 可让不同渲染名称对应不同模板组合，并使用 Go 的 block template 能力。
【新手理解】index 和 article 像两套页面入口，各自把公共 base 与自己的内容模板组合起来。
*/

import (
	"github.com/gin-contrib/multitemplate"
	"github.com/gin-gonic/gin"
)

func createMyRender() multitemplate.Renderer {
	r := multitemplate.NewRenderer()
	r.AddFromFiles("index", "templates/base.html", "templates/index.html")
	r.AddFromFiles("article", "templates/base.html", "templates/article.html")
	return r
}

func main() {
	router := gin.Default()
	router.HTMLRender = createMyRender()

	router.GET("/", func(c *gin.Context) {
		c.HTML(200, "index", gin.H{"title": "Home"})
	})
	router.GET("/article", func(c *gin.Context) {
		c.HTML(200, "article", gin.H{"title": "Article"})
	})

	router.Run(":8080")
}

/*
测试：cd 3.gin/渲染/11_多模板 && go run .
浏览器：http://localhost:8080/ 和 http://localhost:8080/article
预期：均为 200，分别显示 Home 与 Article。
常见失败：缺少依赖时 Go 会提示 no required module provides github.com/gin-contrib/multitemplate；本章节按约束不修改 go.mod。
小练习：增加 about 模板集和 /about 路由。
官方内容核对：官方当前英文页的完整 main/createMyRender 代码已原样落地；中文页无代码块的现状已注明。
*/
