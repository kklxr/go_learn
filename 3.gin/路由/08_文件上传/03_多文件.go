/*
本节：多文件上传

学什么
  用 MultipartForm 解析整张表单，再按同一字段名取出多个文件。

语法
  form, err := c.MultipartForm()
  files := form.File["files"]          // 同一字段名 files，值为切片
  for _, file := range files {
      dst := filepath.Join("./files/", filepath.Base(file.Filename))
      c.SaveUploadedFile(file, dst)
  }

掌握
  1. MultipartForm 返回 *multipart.Form，文件在 form.File
  2. 多文件共用一个字段名，curl 多次 -F "files=@..."
  3. filepath.Base 清理客户端文件名后再拼接保存路径

关键点
  - 字段名写错会得到 nil 切片，循环次数为 0，看起来像“成功但没保存”
  - 先创建 ./files 目录，否则 SaveUploadedFile 会失败

对照：https://gin-gonic.com/zh-cn/docs/routing/upload-file/multiple-file/
*/
package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"path/filepath"
)

func main() {
	router := gin.Default()

	// 将 multipart 表单的内存限制调低（默认 32 MiB）
	router.MaxMultipartMemory = 8 << 20 // 8 MiB

	router.POST("/upload", func(c *gin.Context) {
		// Multipart 表单
		form, err := c.MultipartForm()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		files := form.File["files"]

		for _, file := range files {
			log.Println(file.Filename)

			// 将文件上传到指定目标路径。
			dst := filepath.Join("./files/", filepath.Base(file.Filename))
			c.SaveUploadedFile(file, dst)
		}
		c.String(http.StatusOK, fmt.Sprintf("%d files uploaded!", len(files)))
	})

	router.Run(":8080")
}

/*
官方测试：curl -X POST http://localhost:8080/upload -F "files=@/path/to/test1.zip" -F "files=@/path/to/test2.zip"
预期：200，2 files uploaded!
常见失败：先创建 files 目录。
小练习：遇到保存错误立即返回。
*/
