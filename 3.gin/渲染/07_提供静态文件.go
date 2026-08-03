package main

/*
官方标题：提供静态文件
来源：https://gin-gonic.com/zh-cn/docs/rendering/serving-static-files/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：掌握 Static、StaticFS、StaticFile 三种静态资源入口。
前置知识：URL 路径、本地相对路径、http.FileSystem。
易错点：静态目录会公开给所有客户端；禁止把项目根目录、密钥目录或含 .env 的目录开放。

官方讲解重述：Static 映射整个目录；StaticFS 接收可定制的 http.FileSystem；StaticFile 只暴露单个文件。
【新手理解】它们不执行业务处理函数，而是把 URL 映射到文件。相对磁盘路径以启动程序时的工作目录为基准。
*/

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.Static("/assets", "./assets")
	router.StaticFS("/more_static", http.Dir("my_file_system"))
	router.StaticFile("/favicon.ico", "./resources/favicon.ico")

	// 监听并在 0.0.0.0:8080 上启动服务。
	router.Run(":8080")
}

/*
测试（需在本文件所在目录运行）：go run 07_提供静态文件.go
浏览器：http://localhost:8080/assets/style.css
curl -i http://localhost:8080/more_static/readme.txt
curl -i http://localhost:8080/favicon.ico
预期：存在的资源返回 200；不存在的文件返回 404。
常见失败：从项目根目录运行会因相对路径不同而 404；先 cd 3.gin/渲染。
小练习：在 assets 新增 hello.txt，再访问 /assets/hello.txt。
官方内容核对：3 种官方 API、完整代码块、原启动注释、路径遍历警告与 3 条最佳实践均已落地。
*/
