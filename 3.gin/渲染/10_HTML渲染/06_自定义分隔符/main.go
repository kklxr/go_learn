package main

/*
官方标题：HTML 渲染（自定义分隔符）
来源：https://gin-gonic.com/zh-cn/docs/rendering/html-rendering/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：在加载模板前通过 Delims 更换模板定界符。
前置知识：Go 模板语法。
易错点：Delims 必须在 LoadHTMLGlob 之前调用；模板也必须改用相同定界符。

官方讲解重述：自定义定界符可避免 Go 模板的 {{ }} 与前端框架语法冲突。
【为便于运行补充】官网仅给三行核心片段，这里补齐 package、import、main 和启动语句。
*/

import "github.com/gin-gonic/gin"

func main() {
	router := gin.Default()
	router.Delims("{[{", "}]}")
	// 官网写作 /path/to/templates；为让本地示例可运行，仅将占位路径落到配套目录。
	router.LoadHTMLGlob("templates/*") // 【为便于运行补充】
	router.Run(":8080")                // 【为便于运行补充】
}

/*
测试：cd 3.gin/渲染/10_HTML渲染/06_自定义分隔符 && go run .
预期：模板成功解析并监听 8080；官网片段没有路由，因此请求返回 404。
常见失败：模板仍写 {{ .name }} 时不会按自定义分隔符解析。
小练习：添加路由并渲染 {[{ .name }]}。
官方内容核对：3 行官方核心片段全部落地；路径替换和启动补充均已明确标注。
*/
