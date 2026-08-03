package main

/*
官方标题：AsciiJSON
来源：https://gin-gonic.com/zh-cn/docs/rendering/ascii-json/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：观察非 ASCII 与 HTML 特殊字符如何转成 Unicode 转义序列。
前置知识：UTF-8、JSON 字符串、Unicode 转义。
易错点：\uXXXX 不是乱码，客户端解析 JSON 后仍得到原字符；现代 API 一般直接用 c.JSON。

官方讲解重述：AsciiJSON 产生只含 7 位 ASCII 字符的响应，适合老旧传输层、只接收 ASCII 的消费者或嵌入 ASCII 环境。它也会转义 <、>、&。
【新手理解】网络里传的是转义写法，JSON 解码后应用拿到的依然是“GO语言”和“<br>”。
*/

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
