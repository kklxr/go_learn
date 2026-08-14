/*
本节：用自定义结构体绑定表单

学什么
  绑定嵌套值、嵌套指针和匿名内联结构体；query 字段名保持扁平。

语法
  NestedStruct StructA
  NestedStructPointer *StructA
  NestedAnonyStruct struct { FieldX string `form:"field_x"` }
  c.Bind(&b)

掌握
  1. 三种模式都用扁平 query 名（field_a），不需要 nested.field 前缀
  2. Gin 遍历结构体层次，按各字段的 form 标签取值
  3. 嵌套指针有数据时由 Gin 分配；响应 JSON 才体现对象嵌套

关键点
  - 误传 NestedStruct.FieldA 绑不上 FieldA
  - 本课用 c.Bind：出错会自动写 400，后面的 JSON 仍可能发出

对照：https://gin-gonic.com/zh-cn/docs/binding/bind-form-data-request-with-custom-struct/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type StructA struct {
	FieldA string `form:"field_a"`
}
type StructB struct {
	NestedStruct StructA
	FieldB       string `form:"field_b"`
}
type StructC struct {
	NestedStructPointer *StructA
	FieldC              string `form:"field_c"`
}
type StructD struct {
	NestedAnonyStruct struct {
		FieldX string `form:"field_x"`
	}
	FieldD string `form:"field_d"`
}

func main() {
	router := gin.Default()
	router.GET("/getb", func(c *gin.Context) {
		var b StructB
		c.Bind(&b)
		c.JSON(http.StatusOK, gin.H{"a": b.NestedStruct, "b": b.FieldB})
	})
	router.GET("/getc", func(c *gin.Context) {
		var b StructC
		c.Bind(&b)
		c.JSON(http.StatusOK, gin.H{"a": b.NestedStructPointer, "c": b.FieldC})
	})
	router.GET("/getd", func(c *gin.Context) {
		var b StructD
		c.Bind(&b)
		c.JSON(http.StatusOK, gin.H{"x": b.NestedAnonyStruct, "d": b.FieldD})
	})
	router.Run(":8080")
}

/*
官方测试与预期（go run 13_使用自定义结构体绑定表单数据请求.go）：
curl "http://localhost:8080/getb?field_a=hello&field_b=world"  -> HTTP 200，{"a":{"FieldA":"hello"},"b":"world"}
curl "http://localhost:8080/getc?field_a=hello&field_c=world"  -> HTTP 200，{"a":{"FieldA":"hello"},"c":"world"}
curl "http://localhost:8080/getd?field_x=hello&field_d=world"  -> HTTP 200，{"d":"world","x":{"FieldX":"hello"}}
常见失败：误传 NestedStruct.FieldA。小练习：给 StructA 增加第二个 form 字段。
*/
