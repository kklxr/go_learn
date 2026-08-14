/*
本节：多模板

学什么
  用 gin-contrib/multitemplate 让不同渲染名对应不同模板组合。

语法
  r := multitemplate.NewRenderer()
  r.AddFromFiles("index", "templates/base.html", "templates/index.html")
  r.AddFromFiles("article", "templates/base.html", "templates/article.html")
  router.HTMLRender = createMyRender()
  c.HTML(200, "index", gin.H{"title": "Home"})

掌握
  1. Gin 默认只有一个 html.Template；HTMLRender 可换成多渲染器
  2. AddFromFiles 的第一个参数是 c.HTML 要用的名字
  3. 各页面可共享 base，再叠自己的内容模板

关键点
  - c.HTML 第二个参数是 AddFromFiles 的名字（index/article），不是文件名
  - 缺 gin-contrib/multitemplate 依赖会编不过

对照：https://gin-gonic.com/zh-cn/docs/rendering/multiple-template/
*/
package main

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
