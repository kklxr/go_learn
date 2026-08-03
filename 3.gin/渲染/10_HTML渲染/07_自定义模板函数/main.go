package main

/*
官方标题：HTML 渲染（自定义模板函数）
来源：https://gin-gonic.com/zh-cn/docs/rendering/html-rendering/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：通过 FuncMap 把 Go 函数暴露给模板，并配合自定义分隔符使用。
前置知识：time.Time、模板管道。
易错点：SetFuncMap 必须在 LoadHTMLFiles 前调用，否则解析模板时找不到函数。

官方讲解重述：formatAsDate 接收 time.Time 并格式化日期；模板通过管道把 .now 传给该函数。
【新手理解】模板只负责展示，把复杂格式化逻辑留在可测试的 Go 函数中。
*/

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
