/*
本节：限制上传大小

学什么
  用 MaxBytesReader 给请求体加硬上限，超限返回 413。

语法
  c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxUploadSize)
  err := c.Request.ParseMultipartForm(MaxUploadSize)
  if _, ok := err.(*http.MaxBytesError); ok {
      c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file too large"})
  }
  file, _, err := c.Request.FormFile("file")

掌握
  1. MaxBytesReader 包装 Body，读超字节数就停
  2. ParseMultipartForm 才会真正读 body，并可能返回 *http.MaxBytesError
  3. 超限用 413（StatusRequestEntityTooLarge），不是 400

关键点
  - MaxMultipartMemory 只是解析内存阈值，挡不住超大上传
  - multipart 边界本身也占字节，临界大小的文件可能被判超限

对照：https://gin-gonic.com/zh-cn/docs/routing/upload-file/limit-bytes/
*/
package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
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
