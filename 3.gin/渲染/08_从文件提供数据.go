/*
本节：从文件提供数据

学什么
  在 handler 里用 File / FileFromFS / FileAttachment 按请求发文件。

语法
  c.File("local/file.go")
  c.FileFromFS("fs/file.go", fs)
  c.FileAttachment("local/report-2024-q1.xlsx", "quarterly-report.xlsx")

掌握
  1. File：内联发送本地文件并检测 Content-Type
  2. FileFromFS：从受约束的 http.FileSystem 读
  3. FileAttachment：设 attachment，第二个参数是下载文件名

关键点
  - 磁盘路径、URL、下载文件名是三件事，FileAttachment 只改最后一项
  - 用户输入绝不能直接传给 File，会路径遍历；应约束到 FileFromFS

对照：https://gin-gonic.com/zh-cn/docs/rendering/serving-data-from-file/
*/
package main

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
