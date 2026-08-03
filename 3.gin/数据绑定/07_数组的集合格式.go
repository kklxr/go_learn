/*
官方标题：数组的集合格式
来源：https://gin-gonic.com/zh-cn/docs/binding/collection-format-for-arrays/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：掌握 multi、csv、ssv、tsv、pipes 五种集合格式。
前置知识：查询字符串、URL 编码、Go slice。
易错点：空格、制表符和 | 在 URL/终端中可能需要编码或引号；multi 通常使用重复键。

官方讲解重述：collection_format 告诉表单绑定器如何把一个或多个字符串拆成切片/数组。
这相当于前端在解析 URLSearchParams 后，再按约定的分隔符执行 split。
*/
package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type Filters struct {
	// 		csv：, 分隔
	// 		multi：重复键
	Tags   []string `form:"tags" collection_format:"csv"`     // /search?tags=go,web,api
	Labels []string `form:"labels" collection_format:"multi"` // /search?labels=bug&labels=helpwanted
	// 		ssv：空格分隔
	// 		tsv：制表符分隔
	// 		pipes：| 分隔
	IdsSSV []int    `form:"ids_ssv" collection_format:"ssv"`  // /search?ids_ssv=1 2 3
	IdsTSV []int    `form:"ids_tsv" collection_format:"tsv"`  // /search?ids_tsv=1\t2\t3
	Levels []int    `form:"levels" collection_format:"pipes"` // /search?levels=1|2|3
}

func main() {
	r := gin.Default()
	r.GET("/search", func(c *gin.Context) {
		var f Filters
		if err := c.ShouldBind(&f); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, f)
	})
	r.Run(":8080")
}

/*
测试（官方页给出字段旁请求示例，组合为可运行命令）：
curl "http://localhost:8080/search?tags=go,web,api&labels=bug&labels=helpwanted&ids_ssv=1%202%203&levels=1%7C2%7C3"
预期 HTTP 200，各参数按标签拆成数组。集合默认值：multi/csv 用 default=1;2;3；其他格式使用自然分隔符。
常见失败：PowerShell 把 & 或 | 当运算符，URL 必须加引号。小练习：补一个 tsv 参数并做 URL 编码。
*/
