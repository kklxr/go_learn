package main

/*
官方标题：SecureJSON
来源：https://gin-gonic.com/zh-cn/docs/rendering/secure-json/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：理解顶层 JSON 数组的旧式劫持风险及 SecureJSON 前缀。
前置知识：JSON 数组、script 标签、HTTP 响应体。
易错点：前缀只在顶层数组时出现；现代 API 通常使用 c.JSON 即可；客户端解析前需处理前缀。

官方讲解重述：旧浏览器曾可能把 JSON 数组当 JavaScript 执行。SecureJSON 默认在数组前加 while(1);，令 script 加载无法取得数据，也可自定义前缀。
【新手理解】这像在数据包前加一段“只允许正规客户端拆掉”的保险封条，主要服务于旧浏览器兼容和纵深防御。
*/

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	// 也可以使用自定义的安全 JSON 前缀。
	// router.SecureJsonPrefix(")]}'\n")

	router.GET("/someJSON", func(c *gin.Context) {
		names := []string{"lena", "austin", "foo"}
		// 输出：while(1);["lena","austin","foo"]
		c.SecureJSON(http.StatusOK, names)
	})

	// 监听并在 0.0.0.0:8080 上启动服务。
	router.Run(":8080")
}

/*
测试：go run 02_SecureJSON.go
curl -i http://localhost:8080/someJSON
预期：200，响应体为 while(1);["lena","austin","foo"]。
常见失败：把响应直接交给 JSON.parse 会报错，因为前缀不是 JSON。
小练习：启用 SecureJsonPrefix，观察响应体开头的变化。
官方内容核对：1 个代码块、3 处原注释、自定义前缀和现代浏览器注意事项均已落地。
*/
