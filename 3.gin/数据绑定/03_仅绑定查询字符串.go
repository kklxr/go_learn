/*
官方标题：仅绑定查询字符串
来源：https://gin-gonic.com/zh-cn/docs/binding/only-bind-query-string/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：使用 ShouldBindQuery，理解它与 ShouldBind 的数据源差异。
前置知识：URL 查询字符串、表单请求体。
易错点：结构体仍使用 form 标签；请求体会被完全忽略；重复来源不会互相覆盖。

官方讲解重述：ShouldBindQuery 无论 HTTP 方法是什么，都只读 URL 中 ? 后的参数。
这适合“查询条件在 URL、业务数据在请求体”的接口，可类比前端只读取 location.search 而不读取 fetch body。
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
