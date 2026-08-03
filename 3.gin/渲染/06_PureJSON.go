package main

/*
官方标题：PureJSON
来源：https://gin-gonic.com/zh-cn/docs/rendering/pure-json/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：对比标准 JSON 的 HTML 转义与 PureJSON 的原样输出。
前置知识：JSON、HTML 特殊字符、XSS 基础。
易错点：PureJSON 不代表更“正确”；若响应嵌入 HTML，保留 <、>、& 会减少一层保护。

官方讲解重述：标准编码会把 HTML 特殊字符转成 Unicode 转义；PureJSON 关闭 HTML 转义，适合明确期望原字符的纯 API。v1.11+ 还提供 AbortWithStatusPureJSON。
【新手理解】两条响应解析成对象后值相同，区别主要在 HTTP 原始正文。
*/

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	// 标准 JSON——转义 HTML 字符。
	router.GET("/json", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"html": "<b>Hello, world!</b>"})
	})

	// PureJSON——提供原始字符。
	router.GET("/purejson", func(c *gin.Context) {
		c.PureJSON(http.StatusOK, gin.H{"html": "<b>Hello, world!</b>"})
	})

	router.Run(":8080")
}

/*
测试：go run 06_PureJSON.go
curl http://localhost:8080/json
预期：{"html":"\u003cb\u003eHello, world!\u003c/b\u003e"}
curl http://localhost:8080/purejson
预期：{"html":"<b>Hello, world!</b>"}；两者状态码均为 200。
常见失败：只看 JSON 解码后的值会看不出差别，应观察原始响应体。
小练习：加入 & 字符，对比两个端点。
官方内容核对：1 个代码块、2 条官方 curl、2 个输出、提示和原注释均已落地。
*/
