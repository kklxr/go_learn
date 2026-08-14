/*
本节：Map 作为查询字符串或表单参数

学什么
  把 ids[a]=1234 这种动态键解析成 map[string]string。

语法
  ids := c.QueryMap("ids")          // ?ids[a]=1234&ids[b]=hello
  names := c.PostFormMap("names")   // body: names[first]=thinkerou
  // 结果：ids == map[a:1234 b:hello]

掌握
  1. QueryMap 读 query；PostFormMap 读 body 表单
  2. 字段名是外层 key（"ids"），方括号里是 map 的 key
  3. 返回类型是 map[string]string

关键点
  - 只支持单层方括号，ids[a][b] 不会变成嵌套 map
  - shell 会解释 []，curl 的 URL 和 -d 都要加引号

对照：https://gin-gonic.com/zh-cn/docs/routing/map-as-querystring-or-postform/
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
		ids := c.QueryMap("ids")
		names := c.PostFormMap("names")

		fmt.Printf("ids: %v; names: %v\n", ids, names)
		c.JSON(http.StatusOK, gin.H{
			"ids":   ids,
			"names": names,
		})
	})

	router.Run(":8080")
}

/*
官方测试：curl -X POST "http://localhost:8080/post?ids[a]=1234&ids[b]=hello" -d "names[first]=thinkerou&names[second]=tianou"
预期：200，返回 ids 与 names 两个 map。
常见失败：shell 可能解释 []，请加引号。
小练习：增加 metadata[color]。
*/
