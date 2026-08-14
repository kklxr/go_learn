/*
本节：HTML 渲染（自定义模板函数）

学什么
  用 SetFuncMap 把 Go 函数暴露给模板，可与 Delims 一起用。

语法
  router.Delims("{[{", "}]}")
  router.SetFuncMap(template.FuncMap{"formatAsDate": formatAsDate})
  router.LoadHTMLFiles("./testdata/template/raw.tmpl")
  c.HTML(http.StatusOK, "raw.tmpl", map[string]interface{}{"now": ...})

掌握
  1. SetFuncMap 必须在 LoadHTMLFiles 之前
  2. 模板里用管道调用：{[{ .now | formatAsDate }]}
  3. 函数名字符串必须和模板里写的一致

关键点
  - 先加载模板再注册函数会报 function "formatAsDate" not defined
  - Delims 同样必须在 Load 之前

对照：https://gin-gonic.com/zh-cn/docs/rendering/html-rendering/
*/
package main

import (
	"fmt"
	"html/template"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func formatAsDate(t time.Time) string {
	year, month, day := t.Date()
	return fmt.Sprintf("%d/%02d/%02d", year, month, day)
}

func main() {
	router := gin.Default()
	router.Delims("{[{", "}]}")
	router.SetFuncMap(template.FuncMap{"formatAsDate": formatAsDate})
	router.LoadHTMLFiles("./testdata/template/raw.tmpl")
	router.GET("/raw", func(c *gin.Context) {
		c.HTML(http.StatusOK, "raw.tmpl", map[string]interface{}{
			"now": time.Date(2017, 07, 01, 0, 0, 0, 0, time.UTC),
		})
	})
	router.Run(":8080")
}

/*
测试：cd 3.gin/渲染/10_HTML渲染/07_自定义模板函数 && go run .
curl http://localhost:8080/raw
预期：200，输出 Date: 2017/07/01。
常见失败：先加载模板再注册函数会报 function "formatAsDate" not defined。
小练习：添加 formatAsTime 函数，显示小时和分钟。
官方内容核对：完整 main、formatAsDate、raw.tmpl 与官方结果均已落地。
*/
