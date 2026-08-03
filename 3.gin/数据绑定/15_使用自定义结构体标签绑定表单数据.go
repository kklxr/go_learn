/*
官方标题：使用自定义结构体标签绑定表单数据
来源：https://gin-gonic.com/zh-cn/docs/binding/bind-form-data-custom-struct-tag/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：实现 binding.Binding，用 url 标签代替 form 标签。
前置知识：接口、http.Request、结构体标签。
易错点：官方标识符 customerTag/customerBinding 保持原样；MustBindWith 出错会自动中止；multipart 非请求不能当成错误。

官方讲解重述：无法修改第三方结构体标签时，可自定义绑定器。Bind 先解析普通表单和 multipart，
再由 MapFormWithTag 按 customerTag 映射，最后调用 Gin 验证器。接口要求 Name 与 Bind 两个方法。
*/
package main

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"net/http"
)

const (
	customerTag   = "url"
	defaultMemory = 32 << 20
)

type customerBinding struct{}

func (customerBinding) Name() string { return "form" }
func (customerBinding) Bind(req *http.Request, obj any) error {
	if err := req.ParseForm(); err != nil {
		return err
	}
	if err := req.ParseMultipartForm(defaultMemory); err != nil {
		if err != http.ErrNotMultipart {
			return err
		}
	}
	if err := binding.MapFormWithTag(obj, req.Form, customerTag); err != nil {
		return err
	}
	return validate(obj)
}
func validate(obj any) error {
	if binding.Validator == nil {
		return nil
	}
	return binding.Validator.ValidateStruct(obj)
}

// FormA 是无法修改其标签的外部类型。
type FormA struct {
	FieldA string `url:"field_a"`
}

func main() {
	router := gin.Default()
	router.GET("/list", func(c *gin.Context) {
		var urlBinding = customerBinding{}
		var opt FormA
		if err := c.MustBindWith(&opt, urlBinding); err != nil {
			return
		}
		c.JSON(http.StatusOK, gin.H{"field_a": opt.FieldA})
	})
	router.Run(":8080")
}

/*
官方测试（go run 15_使用自定义结构体标签绑定表单数据.go）：
curl "http://localhost:8080/list?field_a=hello" 预期 HTTP 200：{"field_a":"hello"}。
curl "http://localhost:8080/list" 预期 HTTP 200：{"field_a":""}。
常见失败：把 FormA 标签写成 form 后，本绑定器仍只读取 url。小练习：给 FieldA 增加 binding:"required"，观察缺参时结果。
*/
