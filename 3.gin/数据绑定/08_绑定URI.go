/*
官方标题：绑定 URI
来源：https://gin-gonic.com/zh-cn/docs/binding/bind-uri/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：把路径参数绑定到 Person，并一次完成 required、uuid 验证。
前置知识：Gin :name 路径参数、UUID。
易错点：uri 标签必须与路由参数同名；not-uuid 会在进入业务逻辑前验证失败。

官方讲解重述：ShouldBindUri 读取路由已经匹配出的参数，按 uri 标签填充结构体，再执行 binding 验证。
它把多个 c.Param 调用集中成一个有类型、可验证的输入对象。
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
