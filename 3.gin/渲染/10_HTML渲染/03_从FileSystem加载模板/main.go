/*
本节：HTML 渲染（从 FileSystem 加载模板）

学什么
  用 go:embed、fs.Sub 和 LoadHTMLFS 从 http.FileSystem 加载模板。

语法
  //go:embed templates
  var tmplFS embed.FS
  sub, _ := fs.Sub(tmplFS, "templates")
  r.LoadHTMLFS(http.FS(sub), "**/*.tmpl")
  c.HTML(http.StatusOK, "index.tmpl", gin.H{"title": "From FS"})

掌握
  1. LoadHTMLFS 从 http.FileSystem 读模板（v1.11+）
  2. fs.Sub 去掉 templates 前缀，匹配模式和模板名更干净
  3. 模板编进二进制，运行时不必再带磁盘文件

关键点
  - //go:embed 必须紧邻包级变量，中间不能插别的声明
  - 编译时模板文件必须存在，否则 embed 匹配失败

对照：https://gin-gonic.com/zh-cn/docs/rendering/html-rendering/
*/
package main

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
