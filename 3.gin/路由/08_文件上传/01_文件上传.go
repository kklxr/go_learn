// 官方标题：文件上传
// 来源：https://gin-gonic.com/zh-cn/docs/routing/upload-file/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：认识三种上传 API 与 multipart 内存阈值。
// 前置知识：multipart/form-data 表单。
// 易错点：不能信任客户端报告的 file.Filename；MaxMultipartMemory 不是请求体总大小限制。
//
// 官方讲解重述：c.FormFile 按字段名读取单文件，c.MultipartForm 解析完整表单，
// c.SaveUploadedFile 将文件保存到指定路径。Gin 默认为 multipart 解析使用 32 MiB 内存阈值，
// 超过阈值的部分会写入磁盘临时文件。
// 【新手理解】内存阈值控制“解析时放在哪里”，真正限制上传总大小请学习“限制上传大小”子页。
package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	// 将 multipart 解析的内存阈值降低到 8 MiB。
	router.MaxMultipartMemory = 8 << 20 // 8 MiB

	// 【为便于运行补充】官网总览只展示上面的配置片段，因此补充启动服务的代码。
	router.Run(":8080")
}

/*
测试：
  go run 01_文件上传.go

预期：服务成功监听 8080 端口。本总览页没有注册上传端点，请继续运行“单文件”或“多文件”示例。
常见失败：把 MaxMultipartMemory 误认为文件总大小限制；直接使用 file.Filename 拼接保存路径。
小练习：把内存阈值改成 16 MiB，并写出对应的位移表达式。
官方内容核对：三种上传 API、默认内存阈值、8 MiB 配置片段及文件名安全警告均已覆盖。
*/
