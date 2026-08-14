/*
本节：HTML 渲染（template.HTML 安全警告）

学什么
  对比 html/template 默认转义与 template.HTML 绕过转义。

语法
  router.LoadHTMLGlob("templates/*")
  c.HTML(..., gin.H{"content": template.HTML(userInput)})  // 不转义
  c.HTML(..., gin.H{"content": userInput})                 // 自动转义

掌握
  1. 默认会转义 script 等标签，防 XSS
  2. template.HTML 表示开发者承诺内容安全，不再转义
  3. 用户输入必须当普通 string 传，绝不能转成 template.HTML

关键点
  - template.HTML(用户输入) 就是 XSS
  - 查询参数、用户库字段都算不可信内容

对照：https://gin-gonic.com/zh-cn/docs/rendering/html-rendering/
*/
package main

import (
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.LoadHTMLGlob("templates/*")

	router.GET("/dangerous", func(c *gin.Context) {
		userInput := c.Query("content")
		// 危险：攻击者控制 userInput，例如可传入 script 标签。
		c.HTML(http.StatusOK, "page.tmpl", gin.H{
			"content": template.HTML(userInput), // XSS 漏洞！
		})
	})

	router.GET("/safe", func(c *gin.Context) {
		userInput := c.Query("content")
		// 安全：html/template 会转义 userInput 中的 HTML/JS。
		c.HTML(http.StatusOK, "page.tmpl", gin.H{
			"content": userInput, // 由 html/template 自动转义。
		})
	})

	router.Run(":8080")
}

/*
测试：cd 3.gin/渲染/10_HTML渲染/04_templateHTML安全警告 && go run .
浏览器：http://localhost:8080/safe?content=%3Cb%3Ehello%3C%2Fb%3E
预期：200，页面显示文本 <b>hello</b>；/dangerous 会把它当 HTML，这正是危险点。
常见失败：不要在公网运行 dangerous 路由，它仅用于本地安全教学。
小练习：查看两个响应的“网页源代码”，比较转义后的字符。
官方内容核对：危险片段、安全片段、攻击示例和完整安全警告均已落地；补充代码已明确标注。
*/
