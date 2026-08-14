/*
本节：使用 BindUnmarshaler

学什么
  实现 Gin 的 BindUnmarshaler（UnmarshalParam），自定义表单参数解析。

语法
  func (b *Birthday) UnmarshalParam(param string) error
  var _ binding.BindUnmarshaler = (*Birthday)(nil)
  Birthday `form:"birthday"`
  _ = ctx.BindQuery(&request)

掌握
  1. UnmarshalParam 接收 string，直接改写表单参数
  2. 实现接口后无需 parser 标签，BindQuery 会自动调用
  3. 切片、default 值同样走 UnmarshalParam

关键点
  - 方法写在值接收者上无法改 *b
  - 本课标签没有 parser=；那是 TextUnmarshaler 才需要

对照：https://gin-gonic.com/zh-cn/docs/binding/bind-custom-unmarshaler/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"strings"
)

type Birthday string

func (b *Birthday) UnmarshalParam(param string) error {
	*b = Birthday(strings.Replace(param, "-", "/", -1))
	return nil
}

var _ binding.BindUnmarshaler = (*Birthday)(nil)

func main() {
	route := gin.Default()
	var request struct {
		Birthday         Birthday   `form:"birthday"`
		Birthdays        []Birthday `form:"birthdays" collection_format:"csv"`
		BirthdaysDefault []Birthday `form:"birthdaysDef,default=2020-09-01;2020-09-02" collection_format:"csv"`
	}
	route.GET("/test", func(ctx *gin.Context) { _ = ctx.BindQuery(&request); ctx.JSON(200, request) })
	_ = route.Run(":8088")
}

/*
官方页第二段代码与第一段使用同一请求：curl "localhost:8088/test?birthday=2000-01-01&birthdays=2000-01-01,2000-01-02"
预期 HTTP 200，日期中的 - 均变为 /，默认数组也被转换。常见失败：把方法写在非指针接收者上，无法修改值。
小练习：同时实现 TextUnmarshaler，然后用 parser 标签验证优先级规则。
*/
