/*
本节：文件上传（总览）

学什么
  认识三种上传 API，以及 MaxMultipartMemory 这个「解析内存阈值」。
  真正收文件看 02_单文件 / 03_多文件；硬限制看 04_限制上传大小。

语法
  router := gin.Default()
  router.MaxMultipartMemory = 8 << 20  // 8 MiB；默认 32 MiB
  router.Run(":8080")
  // 后续节才会用到：
  //   c.FormFile("file") / c.MultipartForm() / c.SaveUploadedFile(file, dst)

掌握
  1. FormFile 按字段名取一个文件；MultipartForm 解析整张表单再取切片
  2. SaveUploadedFile 把 FileHeader 写到指定路径
  3. MaxMultipartMemory 控制「解析时放内存还是临时文件」，不是上传总大小上限

关键点
  - 超过内存阈值的部分进磁盘临时文件，请求仍会成功解析
  - 不要信任 file.Filename，保存前用 filepath.Base 清理

对照：https://gin-gonic.com/zh-cn/docs/routing/upload-file/
*/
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
