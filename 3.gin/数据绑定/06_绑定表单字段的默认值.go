/*
本节：绑定表单字段的默认值

学什么
  用 form 标签的 default 选项，给缺失的标量、切片、数组填回退值。

语法
  Name      string    `form:"name,default=William"`
  Friends   []string  `form:"friends,default=Will;Bill"`
  Addresses [2]string `form:"addresses,default=foo bar" collection_format:"ssv"`
  LapTimes  []int     `form:"lap_times,default=1;2;3" collection_format:"csv"`
  err := c.ShouldBind(&req)

掌握
  1. 客户端没传字段时用 default；显式传值则覆盖默认值
  2. 标签选项用逗号分隔，因此 multi/csv 默认值内部用分号
  3. ssv/tsv/pipes 的默认值用各自自然分隔符

关键点
  - multi/csv 默认值误用逗号会被当成下一个选项
  - 无效 collection_format 会绑定失败

对照：https://gin-gonic.com/zh-cn/docs/binding/bind-default-values/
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
