/*
本节：仅绑定查询字符串

学什么
  用 ShouldBindQuery 只读 URL 的 ? 参数，完全忽略请求体。

语法
  Name    string `form:"name"`
  Address string `form:"address"`
  err := c.ShouldBindQuery(&person)

掌握
  1. 结构体仍用 form 标签，不是 query 标签
  2. 无论 GET/POST，ShouldBindQuery 都不读 body
  3. 同名字段同时出现在 query 和 body 时，body 不会覆盖 query

关键点
  - 参数只放 body 会得到空字符串，不是绑定错误
  - POST 时 body 里的同名字段会被完全忽略

对照：https://gin-gonic.com/zh-cn/docs/binding/only-bind-query-string/
*/
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Person struct {
	Name    string `form:"name"`
	Address string `form:"address"`
}

func main() {
	route := gin.Default()
	route.Any("/testing", startPage)
	route.Run(":8085")
}

func startPage(c *gin.Context) {
	var person Person
	// 【新手理解】即使这是 POST，请求体中的同名字段也不参与绑定。
	if err := c.ShouldBindQuery(&person); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"name": person.Name, "address": person.Address})
}

/*
官方测试（go run 03_仅绑定查询字符串.go）：
curl "http://localhost:8085/testing?name=appleboy&address=xyz"
curl -X POST "http://localhost:8085/testing?name=appleboy&address=xyz" -d "name=ignored&address=ignored"
两者预期 HTTP 200：{"address":"xyz","name":"appleboy"}。常见失败：参数只放 body 会得到空字符串。
小练习：改用 ShouldBind，比较 POST 输出。
*/
