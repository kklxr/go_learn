package main

/*
官方标题：从文件提供数据
来源：https://gin-gonic.com/zh-cn/docs/rendering/serving-data-from-file/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：区分 File、FileFromFS 与 FileAttachment。
前置知识：文件路径、Content-Type、Content-Disposition。
易错点：绝不能把未校验的用户输入直接传给 File/FileAttachment，否则会产生路径遍历漏洞。

官方讲解重述：File 内联发送本地文件并检测类型；FileFromFS 从受约束文件系统读取；FileAttachment 设置 attachment 及下载文件名。
【新手理解】“磁盘文件名”“URL”“用户下载时看到的名称”是三个不同概念，FileAttachment 的第二个参数只控制最后一个。
*/

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	// 内联提供文件（在浏览器中显示）。
	router.GET("/local/file", func(c *gin.Context) {
		c.File("local/file.go")
	})

	// 从 http.FileSystem 提供文件。
	var fs http.FileSystem = http.Dir("/var/www/assets")
	router.GET("/fs/file", func(c *gin.Context) {
		c.FileFromFS("fs/file.go", fs)
	})

	// 以自定义文件名提供可下载附件。
	router.GET("/download", func(c *gin.Context) {
		c.FileAttachment("local/report-2024-q1.xlsx", "quarterly-report.xlsx")
	})

	router.Run(":8080")
}

/*
官方安全反例与改法（片段原样保留，注释已翻译）：
// 危险——永远不要这样做
// router.GET("/files/:name", func(c *gin.Context) { c.File(c.Param("name")) })
// 安全思路——约束到指定目录
// var safeFS http.FileSystem = http.Dir("/var/www/public")
// router.GET("/files/:name", func(c *gin.Context) { c.FileFromFS(c.Param("name"), safeFS) })

测试（在 3.gin/渲染 目录）：go run 08_从文件提供数据.go
curl -v http://localhost:8080/download --output report.xlsx
预期：200，Content-Disposition 包含 filename="quarterly-report.xlsx"。
curl http://localhost:8080/local/file
预期：200，并输出 local/file.go 内容。
常见失败：/fs/file 使用官网 Linux 路径，Windows 上通常返回 404；这是官方代码的环境依赖，不擅自替换。
小练习：阅读 filepath.Base，并思考为什么它仍不能代替目录白名单。
官方内容核对：主代码块、安全反例/安全示例、全部 3 种方法、2 条 curl 与路径遍历警告均已落地。
*/
