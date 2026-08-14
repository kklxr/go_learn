/*
本节：使用 TextUnmarshaler

学什么
  自定义类型实现 encoding.TextUnmarshaler，用 parser 标签接入绑定。

语法
  func (b *Birthday) UnmarshalText(text []byte) error
  Birthday `form:"birthday,parser=encoding.TextUnmarshaler"`
  []Birthday `form:"birthdays,parser=encoding.TextUnmarshaler" collection_format:"csv"`
  _ = ctx.BindQuery(&request)

掌握
  1. parser=encoding.TextUnmarshaler 才会走 UnmarshalText
  2. 切片同样加 parser，再配 collection_format
  3. default 值也会经过 UnmarshalText

关键点
  - 漏 parser 选项会回退默认绑定，日期里的 - 不会被替换
  - 方法必须用指针接收者，才能改 *b

对照：https://gin-gonic.com/zh-cn/docs/binding/bind-custom-unmarshaler/
*/
package main

import (
	"encoding"
	"github.com/gin-gonic/gin"
	"strings"
)

type Birthday string

func (b *Birthday) UnmarshalText(text []byte) error {
	*b = Birthday(strings.Replace(string(text), "-", "/", -1))
	return nil
}

var _ encoding.TextUnmarshaler = (*Birthday)(nil)

func main() {
	route := gin.Default()
	var request struct {
		Birthday         Birthday   `form:"birthday,parser=encoding.TextUnmarshaler"`
		Birthdays        []Birthday `form:"birthdays,parser=encoding.TextUnmarshaler" collection_format:"csv"`
		BirthdaysDefault []Birthday `form:"birthdaysDef,default=2020-09-01;2020-09-02,parser=encoding.TextUnmarshaler" collection_format:"csv"`
	}
	route.GET("/test", func(ctx *gin.Context) { _ = ctx.BindQuery(&request); ctx.JSON(200, request) })
	_ = route.Run(":8088")
}

/*
官方测试：curl "localhost:8088/test?birthday=2000-01-01&birthdays=2000-01-01,2000-01-02"
预期 HTTP 200：{"Birthday":"2000/01/01","Birthdays":["2000/01/01","2000/01/02"],"BirthdaysDefault":["2020/09/01","2020/09/02"]}。
常见失败：漏 parser 选项。小练习：让空日期返回 error，而不是静默接受。
*/
