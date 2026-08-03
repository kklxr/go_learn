/*
官方标题：自定义验证器
来源：https://gin-gonic.com/zh-cn/docs/binding/custom-validators/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：注册 bookabledate 字段验证器，并理解跨字段 gtfield 验证。
前置知识：time.Time、类型断言、结构体标签。
易错点：必须先注册再接收请求；标签名须与 RegisterValidation 一致；gtfield=CheckIn 使用 Go 字段名。

官方讲解重述：Gin 底层使用 validator/v10。内置规则不够时可注册 validator.Func。
此例拒绝过去日期，同时要求 CheckOut 晚于 CheckIn。请求流：查询参数 -> 解析时间 -> 执行三项验证 -> handler 响应。
*/
package main

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"net/http"
	"time"
)

// Booking 包含已经绑定并验证的数据。
type Booking struct {
	CheckIn  time.Time `form:"check_in" binding:"required,bookabledate" time_format:"2006-01-02"`
	CheckOut time.Time `form:"check_out" binding:"required,gtfield=CheckIn,bookabledate" time_format:"2006-01-02"`
}

var bookableDate validator.Func = func(fl validator.FieldLevel) bool {
	date, ok := fl.Field().Interface().(time.Time)
	if ok {
		today := time.Now()
		if today.After(date) {
			return false
		}
	}
	return true
}

func main() {
	route := gin.Default()
	// 【为什么】取出 Gin 的验证引擎，把标签名称关联到验证函数。
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("bookabledate", bookableDate)
	}
	route.GET("/bookable", getBookable)
	route.Run(":8085")
}

func getBookable(c *gin.Context) {
	var b Booking
	if err := c.ShouldBindWith(&b, binding.Query); err == nil {
		c.JSON(http.StatusOK, gin.H{"message": "Booking dates are valid!"})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
}

/*
官方测试（go run 02_自定义验证器.go）：
curl "http://localhost:8085/bookable?check_in=2118-04-16&check_out=2118-04-17"
预期 HTTP 200：{"message":"Booking dates are valid!"}。
curl "http://localhost:8085/bookable?check_in=2118-03-10&check_out=2118-03-09"
预期 HTTP 400：CheckOut 的 gtfield 验证失败。常见失败：过去日期触发 bookabledate；非 YYYY-MM-DD 解析失败。
小练习：增加“最多提前一年”的验证。更复杂的跨字段规则还可使用结构体级验证。
*/
