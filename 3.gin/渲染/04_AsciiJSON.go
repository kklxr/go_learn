/*
本节：AsciiJSON

学什么
  用 AsciiJSON 把非 ASCII 和 HTML 特殊字符转成 Unicode 转义。

语法
  c.AsciiJSON(http.StatusOK, data)
  // 输出：{"lang":"GO\u8bed\u8a00","tag":"\u003cbr\u003e"}

掌握
  1. 响应体只含 7 位 ASCII
  2. 中文变成 \uXXXX，< > & 也会转义
  3. JSON 解码后仍是原字符；现代 API 一般用 c.JSON

关键点
  - \uXXXX 不是乱码，是 ASCII 安全写法
  - 和 c.JSON 的差别在原始正文，不在解码后的值

对照：https://gin-gonic.com/zh-cn/docs/rendering/ascii-json/
*/
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.GET("/someJSON", func(c *gin.Context) {
		data := map[string]interface{}{"lang": "GO语言", "tag": "<br>"}
		// 输出：{"lang":"GO\u8bed\u8a00","tag":"\u003cbr\u003e"}
		c.AsciiJSON(http.StatusOK, data)
	})
	// 监听并在 0.0.0.0:8080 上启动服务。
	router.Run(":8080")
}

/*
测试：go run 04_AsciiJSON.go
curl http://localhost:8080/someJSON
预期：状态码 200，输出 {"lang":"GO\u8bed\u8a00","tag":"\u003cbr\u003e"}。
常见失败：PowerShell 可能对显示做处理，可用 curl.exe 明确调用原生 curl。
小练习：添加值 "你好&再见"，预测转义结果后再运行。
官方内容核对：1 个代码块、2 处原注释、官方 curl、输出及适用场景均已落地。
*/
