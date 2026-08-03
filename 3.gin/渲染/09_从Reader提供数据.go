package main

/*
官方标题：从 Reader 提供数据
来源：https://gin-gonic.com/zh-cn/docs/rendering/serving-data-from-reader/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：使用 DataFromReader 把上游响应流式转发给客户端。
前置知识：io.Reader、HTTP 响应头、流式传输。
易错点：此示例运行时依赖外网；上游失败返回 503；生产代码通常应配置超时并关闭 response.Body。

官方讲解重述：DataFromReader 接收状态码、长度、MIME 类型、Reader 和附加响应头，不必把完整文件先读入内存，适合代理资源、动态报告和大文件。
【新手理解】服务器像水管一样边从上游读、边向客户端写，而不是先用一个大桶装完全部内容。
*/

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.GET("/someDataFromReader", func(c *gin.Context) {
		response, err := http.Get("https://raw.githubusercontent.com/gin-gonic/logo/master/color.png")
		if err != nil || response.StatusCode != http.StatusOK {
			c.Status(http.StatusServiceUnavailable)
			return
		}

		reader := response.Body
		contentLength := response.ContentLength
		contentType := response.Header.Get("Content-Type")
		extraHeaders := map[string]string{
			"Content-Disposition": `attachment; filename="gopher.png"`,
		}
		c.DataFromReader(http.StatusOK, contentLength, contentType, reader, extraHeaders)
	})

	router.Run(":8080")
}

/*
测试：go run 09_从Reader提供数据.go
curl -i http://localhost:8080/someDataFromReader --output gopher.png
预期：上游可访问时为 200，Content-Type 为图片类型，Content-Disposition 指定 gopher.png；失败时为 503。
常见失败：网络受限、GitHub 不可达或代理配置错误都会得到 503。
小练习：把 URL 换成一个文本资源，观察 Content-Type 与下载内容。
官方内容核对：方法签名 5 个参数、完整代码块、上游错误分支、附件头及流式用途说明均已落地。
*/
