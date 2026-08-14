/*
本节：绑定 URI

学什么
  用 ShouldBindUri 把路径参数填进结构体，并一次做 required、uuid 验证。

语法
  ID   string `uri:"id" binding:"required,uuid"`
  Name string `uri:"name" binding:"required"`
  route.GET("/:name/:id", handler)
  err := c.ShouldBindUri(&person)

掌握
  1. uri 标签名必须与路由 :param 同名（含大小写）
  2. 绑定后再跑 binding 标签，非法 uuid 直接失败
  3. 多个路径参数集中到一个可验证的结构体

关键点
  - uri:"ID" 对不上 :id，字段绑不上
  - not-uuid 会在进入业务逻辑前验证失败

对照：https://gin-gonic.com/zh-cn/docs/binding/bind-uri/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type Person struct {
	ID   string `uri:"id" binding:"required,uuid"`
	Name string `uri:"name" binding:"required"`
}

func main() {
	route := gin.Default()
	route.GET("/:name/:id", func(c *gin.Context) {
		var person Person
		// 【新手理解】ShouldBindUri 读取路由已经匹配出的参数，按 uri 标签填充结构体，再执行 binding 验证。
		// 它把多个 c.Param 调用集中成一个有类型、可验证的输入对象。
		if err := c.ShouldBindUri(&person); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"name": person.Name, "uuid": person.ID})
	})
	route.Run(":8088")
}

/*
官方测试（go run 08_绑定URI.go）：
curl http://localhost:8088/thinkerou/987fbc97-4bed-5078-9f07-9141ba07c9f3
预期 HTTP 200：{"name":"thinkerou","uuid":"987fbc97-4bed-5078-9f07-9141ba07c9f3"}。
curl http://localhost:8088/thinkerou/not-uuid
预期 HTTP 400，Person.ID 的 uuid 验证失败。常见失败：uri:"ID" 与 :id 大小写不匹配。小练习：再绑定并验证一个数字 age。
*/
