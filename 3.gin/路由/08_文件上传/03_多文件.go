// 官方标题：多文件
// 来源：https://gin-gonic.com/zh-cn/docs/routing/upload-file/multiple-file/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：用 MultipartForm 接收多个文件
// 前置知识：multipart 表单
// 易错点：所有文件使用同一字段名 files
// 官方讲解重述：MultipartForm 按字段名分组文件，循环保存每个 FileHeader。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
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
