// 官方标题：限制上传大小
// 来源：https://gin-gonic.com/zh-cn/docs/routing/upload-file/limit-bytes/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：用 MaxBytesReader 设置硬上限
// 前置知识：请求体读取器
// 易错点：MaxMultipartMemory 不是请求总大小硬限制
// 官方讲解重述：MaxBytesReader 超限即停止；ParseMultipartForm 触发读取并识别 MaxBytesError。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	MaxUploadSize = 1 << 20 // 1 MB
)

func uploadHandler(c *gin.Context) {
	// 包装请求体读取器，只允许读取 MaxUploadSize 字节
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxUploadSize)

	// 解析 multipart 表单
	if err := c.Request.ParseMultipartForm(MaxUploadSize); err != nil {
		if _, ok := err.(*http.MaxBytesError); ok {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": fmt.Sprintf("file too large (max: %d bytes)", MaxUploadSize),
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file form required"})
		return
	}
	defer file.Close()

	c.JSON(http.StatusOK, gin.H{
		"message": "upload successful",
	})
}

func main() {
	r := gin.Default()
	r.POST("/upload", uploadHandler)
	r.Run(":8080")
}

/*
官方测试：上传小于 1 MB 文件；再上传大于 1 MB 文件。
预期：小文件返回 200 upload successful；大文件返回 413 和 max: 1048576 bytes。
常见失败：multipart 边界也占字节，临界文件可能超限。
小练习：改为 5 MiB。
*/
