// 官方标题：Map 作为查询字符串或表单参数
// 来源：https://gin-gonic.com/zh-cn/docs/routing/map-as-querystring-or-postform/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：读取动态键值集合
// 前置知识：Go map
// 易错点：只支持单层方括号
// 官方讲解重述：QueryMap/PostFormMap 把 ids[a]=1 解析成 map。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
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
