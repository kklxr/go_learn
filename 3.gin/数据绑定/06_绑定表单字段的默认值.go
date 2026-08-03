/*
官方标题：绑定表单字段的默认值
来源：https://gin-gonic.com/zh-cn/docs/binding/bind-default-values/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：为缺失的标量、切片和数组表单字段设置默认值。
前置知识：form 标签、slice/array。
易错点：标签选项用逗号分隔，因此 multi/csv 默认值内部用分号；无效 collection_format 会绑定失败。

官方讲解重述：form:"name,default=William" 在客户端没传字段时提供回退值。v1.11 起集合也支持默认值；
multi/csv 用分号，ssv/tsv/pipes 用各自自然分隔符。客户端显式传值时，传入值优先于默认值。
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type Person struct {
	Name      string    `form:"name,default=William"`
	Age       int       `form:"age,default=10"`
	Friends   []string  `form:"friends,default=Will;Bill"` // multi/csv：默认值中使用分号。
	Addresses [2]string `form:"addresses,default=foo bar" collection_format:"ssv"`
	LapTimes  []int     `form:"lap_times,default=1;2;3" collection_format:"csv"`
}

func main() {
	r := gin.Default()
	r.POST("/person", func(c *gin.Context) {
		var req Person
		if err := c.ShouldBind(&req); err != nil { // 根据 Content-Type 推断绑定器。
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, req)
	})
	_ = r.Run(":8080")
}

/*
官方测试（go run 06_绑定表单字段的默认值.go）：curl -X POST http://localhost:8080/person
预期 HTTP 200：{"Name":"William","Age":10,"Friends":["Will","Bill"],"Addresses":["foo","bar"],"LapTimes":[1,2,3]}。
常见失败：默认数字不是合法 int，或 multi/csv 默认值误用逗号。小练习：请求中传 name=Alice，验证它覆盖 William。
*/
