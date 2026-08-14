/*
本节：将模板构建到单一二进制（go:embed）

学什么
  用 embed.FS + ParseFS + SetHTMLTemplate 把模板编进可执行文件。

语法
  //go:embed templates/*
  var templateFS embed.FS
  t := template.Must(template.ParseFS(templateFS, "templates/*.tmpl"))
  router.SetHTMLTemplate(t)
  c.HTML(http.StatusOK, "index.tmpl", nil)

掌握
  1. ParseFS 从嵌入文件系统解析，不再读磁盘
  2. SetHTMLTemplate 把结果交给 Gin
  3. c.HTML 的模板名必须和 ParseFS 得到的名字一致

关键点
  - //go:embed 必须紧贴包级变量
  - 模板 define 名和 c.HTML 第二个参数不一致会 500

对照：https://gin-gonic.com/zh-cn/docs/rendering/bind-single-binary-with-template/
*/
package main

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
