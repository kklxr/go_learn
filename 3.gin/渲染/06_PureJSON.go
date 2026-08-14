/*
本节：PureJSON

学什么
  对比 c.JSON 转义 HTML 字符与 c.PureJSON 原样输出。

语法
  c.JSON(http.StatusOK, gin.H{"html": "<b>Hello, world!</b>"})
  c.PureJSON(http.StatusOK, gin.H{"html": "<b>Hello, world!</b>"})

掌握
  1. 标准 JSON 把 < > & 转成 \u003c 等
  2. PureJSON 关闭 HTML 转义，正文保留原字符
  3. 解码后的对象值相同，差别在原始响应体

关键点
  - 响应要嵌进 HTML 时，PureJSON 少一层转义保护
  - 对比必须看原始正文，不要只看 JSON.parse 结果

对照：https://gin-gonic.com/zh-cn/docs/rendering/pure-json/
*/
package main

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
