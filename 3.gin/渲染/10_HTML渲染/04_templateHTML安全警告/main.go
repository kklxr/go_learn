package main

/*
官方标题：HTML 渲染（template.HTML 安全警告）
来源：https://gin-gonic.com/zh-cn/docs/rendering/html-rendering/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：对比默认自动转义与 template.HTML 绕过转义。
前置知识：XSS、HTML 转义、查询参数。
易错点：永远不要把用户输入、用户填写的数据库字段或其他不可信内容转换为 template.HTML。

官方讲解重述：html/template 默认防御 XSS；template.HTML 是开发者对内容安全性的承诺，会主动绕过保护。官网的危险与安全片段均保留在两个路由中。
【为便于运行补充】官网只给两个处理片段；这里补齐路由、模板加载和 main，片段内部逻辑不变。
*/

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
