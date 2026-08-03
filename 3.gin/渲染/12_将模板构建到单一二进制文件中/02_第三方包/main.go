package main

/*
官方标题：将模板构建到单一二进制文件中（使用第三方包）
来源：https://gin-gonic.com/zh-cn/docs/rendering/bind-single-binary-with-template/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：读懂 go-assets-builder 风格的 Assets.Files 遍历与模板解析流程。
前置知识：io.Reader、html/template、代码生成资源表。
易错点：官网推荐优先使用 go:embed；官方第三方示例依赖生成的 Assets，本目录用明确标注的教学桩补足该变量。

官方讲解重述：旧方案由第三方工具把文件生成成 Go 数据，再遍历文件表、过滤 .tmpl、读取内容并按资源路径创建模板。
【新手理解】loadTemplate 的工作相当于把生成代码中的虚拟文件逐个还原给模板引擎。
*/

import (
	"html/template"
	"io"
	"strings"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.New()
	t, err := loadTemplate()
	if err != nil {
		panic(err)
	}
	router.SetHTMLTemplate(t)
	router.GET("/", func(c *gin.Context) {
		c.HTML(200, "/html/index.tmpl", nil)
	})
	router.Run(":8080")
}

// loadTemplate 加载由 go-assets-builder 嵌入的模板。
func loadTemplate() (*template.Template, error) {
	t := template.New("")
	for name, file := range Assets.Files {
		if file.IsDir() || !strings.HasSuffix(name, ".tmpl") {
			continue
		}
		h, err := io.ReadAll(file)
		if err != nil {
			return nil, err
		}
		t, err = t.New(name).Parse(string(h))
		if err != nil {
			return nil, err
		}
	}
	return t, nil
}

/*
测试：cd 3.gin/渲染/12_将模板构建到单一二进制文件中/02_第三方包 && go run .
curl http://localhost:8080/
预期：200，输出 Third-party assets template。
常见失败：真实项目忘记运行资源生成器时 Assets 未定义；新项目直接选上一个 go:embed 示例。
小练习：在 assets_stub.go 再加一个模板，并注册对应路由。
官方内容核对：第三方方案的 main、loadTemplate、原英文注释译文和完整错误分支均已落地；缺失生成物已标为补充。
*/
