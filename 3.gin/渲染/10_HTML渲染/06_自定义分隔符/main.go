/*
本节：HTML 渲染（自定义分隔符）

学什么
  在加载模板前用 Delims 把 {{ }} 换成自定义定界符。

语法
  router.Delims("{[{", "}]}")
  router.LoadHTMLGlob("templates/*")

掌握
  1. Delims(left, right) 改模板定界符
  2. 必须在 LoadHTMLGlob 之前调用
  3. 模板正文也必须用同一对定界符

关键点
  - 先 Load 再 Delims 无效，解析时仍按默认 {{ }}
  - 模板仍写 {{ .name }} 时不会被自定义分隔符解析

对照：https://gin-gonic.com/zh-cn/docs/rendering/html-rendering/
*/
package main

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
