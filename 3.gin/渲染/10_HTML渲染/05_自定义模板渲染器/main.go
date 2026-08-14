/*
本节：HTML 渲染（自定义模板渲染器）

学什么
  自己 ParseFiles，再用 SetHTMLTemplate 把 *template.Template 交给 Gin。

语法
  html := template.Must(template.ParseFiles("file1", "file2"))
  router.SetHTMLTemplate(html)

掌握
  1. 不必只用 LoadHTMLGlob/Files，可自行组装模板树
  2. SetHTMLTemplate 安装解析结果
  3. template.Must 解析失败会 panic

关键点
  - SetHTMLTemplate 必须在注册路由、处理请求之前完成
  - 本例未注册业务路由，访问任意路径是 404

对照：https://gin-gonic.com/zh-cn/docs/rendering/html-rendering/
*/
package main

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
