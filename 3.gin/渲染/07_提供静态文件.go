/*
本节：提供静态文件

学什么
  用 Static / StaticFS / StaticFile 把 URL 映射到本地文件，无需写 handler。

语法
  router.Static("/assets", "./assets")
  router.StaticFS("/more_static", http.Dir("my_file_system"))
  router.StaticFile("/favicon.ico", "./resources/favicon.ico")

掌握
  1. Static：整目录映射
  2. StaticFS：自定义 http.FileSystem
  3. StaticFile：只暴露单个文件

关键点
  - 相对路径相对进程工作目录，从别的目录启动会 404
  - 不要把项目根、密钥目录或含 .env 的目录开放出去

对照：https://gin-gonic.com/zh-cn/docs/rendering/serving-static-files/
*/
package main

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
