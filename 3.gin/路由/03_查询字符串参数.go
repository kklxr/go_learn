/*
本节：查询字符串参数

学什么
  从 URL 的 ?key=value 读取查询参数：Query 与 DefaultQuery。

语法
  firstname := c.DefaultQuery("firstname", "Guest")  // 缺失时用默认值
  lastname := c.Query("lastname")                    // 缺失时返回 ""

掌握
  1. c.Query("key") 等价于 c.Request.URL.Query().Get("key")
  2. c.DefaultQuery("key", "默认值")：有值用值，没有用默认值
  3. 查询参数在路径之后、以 ? 开头，多个用 & 连接

关键点
  - Query 缺失时返回空串，不是 error，容易当成“有这个字段”
  - PowerShell 里含 & 的 URL 必须加引号

对照：https://gin-gonic.com/zh-cn/docs/routing/querystring-param/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func welcome(c *gin.Context)  {
	firstname := c.DefaultQuery("firstname", "Guest")
	lastname := c.Query("lastname")
	c.String(http.StatusOK, "Hello %s %s", firstname, lastname)
}
func main() {
	router := gin.Default()

	// 查询字符串参数使用已有的底层 request 对象解析。
	// 此请求对应的 URL：/welcome?firstname=Jane&lastname=Doe
	router.GET("/welcome", welcome)
	router.Run(":8080")
}

/*
官方测试：curl "http://localhost:8080/welcome?firstname=Jane&lastname=Doe"；curl "http://localhost:8080/welcome?lastname=Doe"
预期：200，输出 Hello Jane Doe、Hello Guest Doe。
常见失败：PowerShell 中含 & 的 URL 必须加引号。
小练习：增加 title 默认值。
*/
