/*
本节：查询字符串和表单

学什么
  同一请求里分别读 URL query 和 body 表单，两套 API 互不交叉。

语法
  id := c.Query("id")                         // 读 ?id=
  page := c.DefaultQuery("page", "0")         // 读 ?page=，缺省 "0"
  name := c.PostForm("name")                  // 读 body 表单
  message := c.PostForm("message")

掌握
  1. Query / DefaultQuery 只读 URL 的 ? 后面
  2. PostForm / DefaultPostForm 只读请求体
  3. 定位/分页放 query，提交内容放 body，是常见拆法

关键点
  - 把 id 放进 -d 表单后，c.Query("id") 仍然读不到
  - 两套 API 同名也不会互相兜底

对照：https://gin-gonic.com/zh-cn/docs/routing/query-and-post-form/
*/
package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
)

func main() {
	router := gin.Default()

	router.POST("/post", func(c *gin.Context) {
		id := c.Query("id")
		page := c.DefaultQuery("page", "0")
		name := c.PostForm("name")
		message := c.PostForm("message")

		fmt.Printf("id: %s; page: %s; name: %s; message: %s\n", id, page, name, message)
		c.String(http.StatusOK, "id: %s; page: %s; name: %s; message: %s", id, page, name, message)
	})

	router.Run(":8080")
}

/*
官方测试：curl -X POST "http://localhost:8080/post?id=1234&page=1" -d "name=manu&message=this_is_great"
预期：200，输出 id、page、name、message。
常见失败：把 id 放入 -d 后 Query 仍读不到。
小练习：省略 page 验证默认 0。
*/
