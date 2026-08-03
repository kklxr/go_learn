package main

/*
官方标题：HTML 渲染（从 http.FileSystem 加载模板，v1.11+）
来源：https://gin-gonic.com/zh-cn/docs/rendering/html-rendering/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：用 go:embed、fs.Sub 和 LoadHTMLFS 加载嵌入模板。
前置知识：embed.FS、http.FileSystem。
易错点：go:embed 必须紧邻包级变量；模板文件必须在编译时存在。

官方讲解重述：模板由 http.FileSystem 提供时使用 LoadHTMLFS。fs.Sub 去掉 templates 前缀，使匹配模式和模板名更清晰。
【新手理解】模板会进入程序二进制，运行时无需再从磁盘寻找它。
*/

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed templates
var tmplFS embed.FS

func main() {
	r := gin.Default()
	sub, _ := fs.Sub(tmplFS, "templates")
	r.LoadHTMLFS(http.FS(sub), "**/*.tmpl")
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.tmpl", gin.H{"title": "From FS"})
	})
	r.Run(":8080")
}

/*
测试：cd 3.gin/渲染/10_HTML渲染/03_从FileSystem加载模板 && go run .
curl http://localhost:8080/
预期：200，正文包含 From FS。
常见失败：删除 templates 后编译会报 go:embed pattern 无匹配。
小练习：构建 exe，复制到无 templates 的目录后运行，验证模板仍可用。
官方内容核对：完整 import、go:embed、fs.Sub、LoadHTMLFS 与模板资源均已落地。
*/
