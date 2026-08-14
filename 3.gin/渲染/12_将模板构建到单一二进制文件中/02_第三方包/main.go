/*
本节：将模板构建到单一二进制（第三方包）

学什么
  遍历生成资源表 Assets.Files，按路径 Parse 后再 SetHTMLTemplate。

语法
  router := gin.New()
  t, err := loadTemplate()
  router.SetHTMLTemplate(t)
  c.HTML(200, "/html/index.tmpl", nil)
  t.New(name).Parse(string(h))   // 按资源路径建模板

掌握
  1. 旧方案把文件生成进 Go 数据，运行时遍历 Assets.Files
  2. 过滤目录和非 .tmpl，ReadAll 后再 Parse
  3. c.HTML 的名字是资源路径（本例 /html/index.tmpl）

关键点
  - 官网优先推荐上一节 go:embed，新项目不必走第三方生成器
  - 模板名是资源表里的 path，不是短文件名

对照：https://gin-gonic.com/zh-cn/docs/rendering/bind-single-binary-with-template/
*/
package main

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
