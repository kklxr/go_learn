package main

/*
官方标题：将模板构建到单一二进制文件中（使用 //go:embed，推荐）
来源：https://gin-gonic.com/zh-cn/docs/rendering/bind-single-binary-with-template/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：用 Go 标准库 embed 将模板编译进可执行文件。
前置知识：embed.FS、template.ParseFS。
易错点：go:embed 指令不能与变量隔开；匹配不到模板会在编译时报错；template 名必须与 c.HTML 一致。

官方讲解重述：Go 1.16 起无需第三方工具即可嵌入文件。ParseFS 从嵌入文件系统解析模板，SetHTMLTemplate 把结果交给 Gin。
【新手理解】编译后只分发一个 exe，模板不会因漏复制而丢失。
*/

import (
	"embed"
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed templates/*
var templateFS embed.FS

func main() {
	router := gin.Default()
	t := template.Must(template.ParseFS(templateFS, "templates/*.tmpl"))
	router.SetHTMLTemplate(t)
	router.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.tmpl", nil)
	})
	router.Run(":8080")
}

/*
测试：cd 3.gin/渲染/12_将模板构建到单一二进制文件中/01_go_embed推荐 && go run .
curl http://localhost:8080/
预期：200，输出模板中的 Embedded template。
常见失败：模板内部 define 的名称与 index.tmpl 不一致会导致 500。
小练习：go build 后仅复制二进制到临时目录运行。
官方内容核对：go:embed 推荐方案的完整代码块和“无需第三方依赖”说明均已落地。
*/
