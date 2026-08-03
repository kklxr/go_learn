/*
官方标题：绑定自定义反序列化器（BindUnmarshaler 示例）
来源：https://gin-gonic.com/zh-cn/docs/binding/bind-custom-unmarshaler/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：实现 Gin 专用 BindUnmarshaler，并理解它与 TextUnmarshaler 的优先级。
前置知识：接口、表单绑定。
易错点：同时实现两个接口时默认优先 BindUnmarshaler；显式 parser=encoding.TextUnmarshaler 可改变选择。

官方讲解重述：UnmarshalParam 接收 string，更贴近 Gin 表单参数；适合需要自定义错误消息或覆盖绑定行为的类型。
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
