/*
本节：将请求体绑定到不同结构体

学什么
  用 ShouldBindBodyWith 对同一请求体尝试多种结构体，避免 body 只能读一次。

语法
  Foo string `json:"foo" xml:"foo" binding:"required"`
  errA := c.ShouldBindBodyWith(&objA, binding.JSON)
  errB := c.ShouldBindBodyWith(&objB, binding.JSON)

掌握
  1. 第一次 ShouldBindBodyWith 读 body 并缓存到 Context
  2. 第二次复用缓存，不会 EOF
  3. 先试 formA 再试 formB，都不匹配才 400

关键点
  - 普通 ShouldBind 会消费 body，第二次再绑会读到 EOF
  - 仅多次绑 body 时才需要 BodyWith；Query/Form 不读 body

对照：https://gin-gonic.com/zh-cn/docs/binding/bind-body-into-different-structs/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"net/http"
)

type formA struct {
	Foo string `json:"foo" xml:"foo" binding:"required"`
}
type formB struct {
	Bar string `json:"bar" xml:"bar" binding:"required"`
}

func main() {
	router := gin.Default()
	router.POST("/bind", func(c *gin.Context) {
		objA := formA{}
		objB := formB{}
		// 这里读取 c.Request.Body，并把结果存到上下文中。
		if errA := c.ShouldBindBodyWith(&objA, binding.JSON); errA == nil {
			c.JSON(http.StatusOK, gin.H{"message": "matched formA", "foo": objA.Foo})
			return
		}
		// 此时复用上下文里已经保存的请求体。
		if errB := c.ShouldBindBodyWith(&objB, binding.JSON); errB == nil {
			c.JSON(http.StatusOK, gin.H{"message": "matched formB", "bar": objB.Bar})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "request body did not match any known format"})
	})
	router.Run(":8080")
}

/*
官方测试（go run 14_将请求体绑定到不同的结构体.go）：
curl -X POST http://localhost:8080/bind -H "Content-Type: application/json" -d "{\"foo\":\"hello\"}"
预期 HTTP 200：{"foo":"hello","message":"matched formA"}。
curl -X POST http://localhost:8080/bind -H "Content-Type: application/json" -d "{\"bar\":\"world\"}"
预期 HTTP 200：{"bar":"world","message":"matched formB"}。两字段均缺失预期 400。
常见失败：改成 ShouldBind 后第二次读到 EOF。小练习：增加 formC 并作为第三种格式尝试。
*/
