/*
官方标题：绑定请求头
来源：https://gin-gonic.com/zh-cn/docs/binding/bind-header/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：使用 header 标签和 ShouldBindHeader 绑定 HTTP 请求头。
前置知识：HTTP header、Go 零值。
易错点：请求头名不区分大小写；未加 required 时缺失字段只得到零值；Rate 不是整数会绑定失败。

官方讲解重述：header 绑定适合提取限流信息、认证令牌或自定义元数据，避免逐个 c.GetHeader。
绑定完成后得到普通结构体；它不会读取 query 或 body。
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
