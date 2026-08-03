package main

/*
官方标题：HTML 渲染（自定义模板渲染器）
来源：https://gin-gonic.com/zh-cn/docs/rendering/html-rendering/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：用 SetHTMLTemplate 安装自己解析的 html.Template。
前置知识：template.ParseFiles、template.Must。
易错点：template.Must 在解析失败时 panic；SetHTMLTemplate 应在注册/处理请求前完成。

官方讲解重述：除了 LoadHTMLGlob/Files，也可以自行解析模板，再把结果交给 Gin。
【新手理解】Gin 负责渲染调用，模板如何组装可以由应用自己决定。
*/

import (
	"html/template"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	html := template.Must(template.ParseFiles("file1", "file2"))
	router.SetHTMLTemplate(html)
	router.Run(":8080")
}

/*
测试：cd 3.gin/渲染/10_HTML渲染/05_自定义模板渲染器 && go run .
预期：模板解析成功，服务监听 8080；官网示例没有注册业务路由，访问任意路径为 404。
常见失败：从其他目录运行找不到 file1/file2。
小练习：注册路由并用 c.HTML 渲染 file1。
官方内容核对：官方 import 和完整 main 原样落地；为满足文件路径增加了最小模板资源。
*/
