/*
官方标题：绑定 HTML 复选框
来源：https://gin-gonic.com/zh-cn/docs/binding/bind-html-checkbox/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：把同名复选框的多个值绑定到 []string。
前置知识：HTML form、checkbox、模板加载。
易错点：form:"colors[]" 必须与 HTML name="colors[]" 完全一致；未选中时浏览器不会提交该字段。

官方讲解重述：多个选中的 checkbox 会提交多个同名值，Gin 将它们直接聚合为切片。
[] 后缀是 HTML 命名约定，不是 Go 语法要求。因为示例依赖模板，页面按要求建立独立目录。
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type myForm struct {
	Colors []string `form:"colors[]"`
}

func main() {
	router := gin.Default()
	// 【易错】请在本目录运行，templates/* 是相对当前工作目录查找的。
	router.LoadHTMLGlob("templates/*")
	router.GET("/", func(c *gin.Context) { c.HTML(http.StatusOK, "form.html", nil) })
	router.POST("/", func(c *gin.Context) {
		var fakeForm myForm
		if err := c.ShouldBind(&fakeForm); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"color": fakeForm.Colors})
	})
	router.Run(":8080")
}

/*
官方测试（先 cd 到本目录，再 go run main.go）：
curl -X POST http://localhost:8080/ -d "colors[]=red&colors[]=green&colors[]=blue"
预期 HTTP 200：{"color":["red","green","blue"]}。只传 green 得到 ["green"]；不传得到 []（JSON 中通常为 null 或空切片表现取决于绑定结果）。
常见失败：从上级目录运行导致 templates/* 找不到；form 标签与 HTML name 不一致。小练习：增加 yellow 复选框。
*/
