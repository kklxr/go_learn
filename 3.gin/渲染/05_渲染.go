package main

/*
官方标题：渲染
来源：https://gin-gonic.com/zh-cn/docs/rendering/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：建立“状态码 + 数据 + 输出格式”的整体模型，并按查询参数切换格式。
前置知识：HTTP 响应、查询参数、switch。
易错点：官方提到 Accept 头或查询参数，但示例实际演示的是 format 查询参数；不要误以为本例自动解析 Accept。

官方讲解重述：Gin 的渲染方法会设置 Content-Type、序列化数据并写入响应。JSON、XML、YAML、TOML 与 ProtoBuf 具有相同调用形态。本例让同一份 user 数据根据 format 输出不同格式。
【新手理解】路由和业务数据不变，只切换“序列化器”，类似前端把同一对象选择性导出为 JSON 或 YAML。
*/

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.GET("/user", func(c *gin.Context) {
		user := gin.H{"name": "Lena", "role": "admin"}
		// 【为什么】查询参数是官网示例选择格式的开关。
		switch c.Query("format") {
		case "xml":
			c.XML(http.StatusOK, user)
		case "yaml":
			c.YAML(http.StatusOK, user)
		default:
			c.JSON(http.StatusOK, user)
		}
	})
	router.Run(":8080")
}

/*
测试：go run 05_渲染.go
curl -i http://localhost:8080/user
curl -i "http://localhost:8080/user?format=xml"
curl -i "http://localhost:8080/user?format=yaml"
预期：均为 200，数据相同，Content-Type 与正文格式不同。
常见失败：format=JSON 会进入 default，因为 switch 区分大小写。
小练习：按官网列出的共同模式增加 TOML 分支。
官方内容核对：官方调用模式片段、完整 main、章节 11 项索引含义均已重述；原英文注释已翻译。
*/
