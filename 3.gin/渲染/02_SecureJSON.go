/*
本节：SecureJSON

学什么
  用 SecureJSON 给顶层 JSON 数组加前缀，防止旧式 JSON 劫持。

语法
  router.SecureJsonPrefix(")]}'\n")   // 可选，自定义前缀
  c.SecureJSON(http.StatusOK, names)

掌握
  1. 顶层是数组时默认前缀 while(1);
  2. 可用 SecureJsonPrefix 改前缀
  3. 现代 API 一般直接用 c.JSON

关键点
  - 前缀只在顶层数组时出现，对象不会加
  - 客户端解析前必须去掉前缀，直接 JSON.parse 会失败

对照：https://gin-gonic.com/zh-cn/docs/rendering/secure-json/
*/
package main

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
