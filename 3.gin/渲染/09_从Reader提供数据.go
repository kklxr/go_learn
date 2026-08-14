/*
本节：从 Reader 提供数据

学什么
  用 DataFromReader 把 io.Reader 流式写入响应，不必整份读进内存。

语法
  c.Status(http.StatusServiceUnavailable)
  c.DataFromReader(http.StatusOK, contentLength, contentType, reader, extraHeaders)

掌握
  1. 五个参数：状态码、长度、MIME、Reader、附加响应头
  2. extraHeaders 可设 Content-Disposition 等
  3. 上游失败时本例直接 503

关键点
  - 适合代理、大文件；不要先把全部内容读进 []byte 再写
  - 生产应设超时并关闭 response.Body（本示例未做）

对照：https://gin-gonic.com/zh-cn/docs/rendering/serving-data-from-reader/
*/
package main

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
