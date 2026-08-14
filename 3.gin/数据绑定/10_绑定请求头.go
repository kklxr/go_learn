/*
本节：绑定请求头

学什么
  用 header 标签和 ShouldBindHeader 把 HTTP 请求头填进结构体。

语法
  Rate   int    `header:"Rate"`
  Domain string `header:"Domain"`
  err := c.ShouldBindHeader(&h)

掌握
  1. 标签名对应请求头名；不读 query 或 body
  2. 未加 binding:"required" 时，缺失字段只得到零值
  3. int 字段无法转换（如 Rate:abc）会绑定失败

关键点
  - 请求头名不区分大小写
  - 本课未加 required，漏头不会 400，而是 Rate=0、Domain=""

对照：https://gin-gonic.com/zh-cn/docs/binding/bind-header/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type testHeader struct {
	Rate   int    `header:"Rate"`
	Domain string `header:"Domain"`
}

func main() {
	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		h := testHeader{}
		if err := c.ShouldBindHeader(&h); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"Rate": h.Rate, "Domain": h.Domain})
	})
	r.Run(":8080")
}

// 官方提示：可这样要求认证头：type authHeader struct { Token string `header:"Authorization" binding:"required"` }

/*
官方测试（go run 10_绑定请求头.go）：curl -H "Rate:300" -H "Domain:music" http://localhost:8080/
预期 HTTP 200：{"Domain":"music","Rate":300}。curl http://localhost:8080/ 预期零值：{"Domain":"","Rate":0}。
常见失败：Rate:abc 无法转换为 int。小练习：加入必填 Authorization，并观察缺失时的 400。
*/
