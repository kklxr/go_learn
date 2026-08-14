/*
本节：路径参数

学什么
  从 URL 路径取动态段：:name 匹配一段，*action 匹配剩余路径。

语法
  router.GET("/user/:name", handler)
  router.GET("/user/:name/*action", handler)
  name := c.Param("name")
  action := c.Param("action")  // 值带前导 /，如 /send

掌握
  1. :param 只匹配一段；*wildcard 匹配该位置之后全部
  2. 取值用 c.Param("名字")，名字必须和路由里的标识符一致
  3. /user/:name 不匹配 /user 和 /user/

关键点
  - *action 的值含前导斜杠
  - 两套模式争同一请求会 panic（歧义路由）

对照：https://gin-gonic.com/zh-cn/docs/routing/param-in-path/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func user(c *gin.Context)  {
	name := c.Param("name")
	c.String(http.StatusOK, "Hello %s", name)
}
func userAction(c *gin.Context)  {
	name := c.Param("name")
	action := c.Param("action")
	message := name + " is " + action
	c.String(http.StatusOK, message)
}
func main() {
	router := gin.Default()

	// 此处理函数匹配 /user/john，但不匹配 /user/ 或 /user
	router.GET("/user/:name", user)

	// 此处理函数会匹配 /user/john/，也会匹配 /user/john/send
	// 如果没有其他路由匹配 /user/john，它会重定向到 /user/john/
	router.GET("/user/:name/*action", userAction)

	router.Run(":8080")
}

/*
官方测试：curl http://localhost:8080/user/john；curl http://localhost:8080/user/john/send；curl http://localhost:8080/user/john/
预期：200，分别输出 Hello john、john is /send、john is /。
常见失败：404 表示方法或路径不匹配；端口占用会导致启动失败。
小练习：新增 /book/:id。
*/
