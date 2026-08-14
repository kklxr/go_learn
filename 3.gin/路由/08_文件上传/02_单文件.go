/*
本节：单文件上传

学什么
  用 FormFile 按字段名接收一个文件，再用 SaveUploadedFile 保存。

语法
  router.MaxMultipartMemory = 8 << 20
  file, err := c.FormFile("file")           // 字段名必须与表单一致
  log.Println(file.Filename, file.Size)
  c.SaveUploadedFile(file, dst)             // dst 是保存路径

掌握
  1. FormFile("file") 的参数是表单字段名，不是文件名
  2. 返回 *multipart.FileHeader，含 Filename、Size
  3. curl 用 -F "file=@路径" 发送 multipart

关键点
  - 保存路径不要直接拼 file.Filename，先 filepath.Base
  - 本例保存代码被注释了，先确认 files 目录存在再打开

对照：https://gin-gonic.com/zh-cn/docs/routing/upload-file/single-file/
*/
package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	// "path/filepath"
)

func main() {
	router := gin.Default()

	// 将 multipart 表单的内存限制调低（默认 32 MiB）
	router.MaxMultipartMemory = 8 << 20 // 8 MiB

	router.POST("/upload", func(c *gin.Context) {
		// 单个文件
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		log.Println(file.Filename, file.Size)

		// 将文件上传到指定目标路径。
		// dst := filepath.Join("./files/", filepath.Base(file.Filename))
		// c.SaveUploadedFile(file, dst)

		c.String(http.StatusOK, fmt.Sprintf("'%s' uploaded!", file.Filename))
	})

	router.Run(":8080")
}

/*
官方测试：curl -X POST http://localhost:8080/upload -F "file=@/path/to/your/file.zip" -H "Content-Type: multipart/form-data"
预期：200，''file.zip'' uploaded!
常见失败：先创建 files 目录；路径不存在会保存失败。
小练习：检查 SaveUploadedFile 的错误。
*/
