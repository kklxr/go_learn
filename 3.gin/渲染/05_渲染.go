/*
本节：渲染

学什么
  同一份数据按查询参数切换 JSON / XML / YAML，三种渲染 API 形态相同。

语法
  switch c.Query("format") {
  case "xml":
    c.XML(http.StatusOK, user)
  case "yaml":
    c.YAML(http.StatusOK, user)
  default:
    c.JSON(http.StatusOK, user)
  }

掌握
  1. JSON/XML/YAML 都是「状态码 + 数据」，只换序列化器
  2. 本例用 format 查询参数选格式，没有解析 Accept 头
  3. 未匹配的 format 走 default（JSON）

关键点
  - switch 区分大小写，format=JSON 会落到 default
  - 本文件不演示 Accept 内容协商

对照：https://gin-gonic.com/zh-cn/docs/rendering/
*/
package main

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
