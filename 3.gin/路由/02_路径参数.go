// 官方标题：路径参数
// 来源：https://gin-gonic.com/zh-cn/docs/routing/param-in-path/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：掌握 :name 与 *action
// 前置知识：URL 路径段
// 易错点：*action 含前导 /；歧义路由会 panic
// 官方讲解重述：冒号捕获单段，星号捕获后续全部路径；c.Param 读取值。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	// 此处理函数匹配 /user/john，但不匹配 /user/ 或 /user
	router.GET("/user/:name", func(c *gin.Context) {
		name := c.Param("name")
		c.String(http.StatusOK, "Hello %s", name)
	})

	// 此处理函数会匹配 /user/john/，也会匹配 /user/john/send
	// 如果没有其他路由匹配 /user/john，它会重定向到 /user/john/
	router.GET("/user/:name/*action", func(c *gin.Context) {
		name := c.Param("name")
		action := c.Param("action")
		message := name + " is " + action
		c.String(http.StatusOK, message)
	})

	router.Run(":8080")
}

/*
官方测试：curl http://localhost:8080/user/john；curl http://localhost:8080/user/john/send；curl http://localhost:8080/user/john/
预期：200，分别输出 Hello john、john is /send、john is /。
常见失败：404 表示方法或路径不匹配；端口占用会导致启动失败。
小练习：新增 /book/:id。
*/
