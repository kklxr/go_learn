/*
官方标题：绑定自定义反序列化器（encoding.TextUnmarshaler 示例）
来源：https://gin-gonic.com/zh-cn/docs/binding/bind-custom-unmarshaler/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：用标准 encoding.TextUnmarshaler 改写自定义类型的绑定过程。
前置知识：Go 接口、方法集、指针接收者。
易错点：标签必须写 parser=encoding.TextUnmarshaler；未实现接口的类型会回退到默认逻辑。

官方讲解重述：Gin v1.12 可让 URI/query 绑定调用类型的 UnmarshalText。本例把日期中的 - 换成 /；
编译期接口断言能在方法签名写错时立刻报错。页面有两个独立 main，因此按要求拆成两个文件。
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
