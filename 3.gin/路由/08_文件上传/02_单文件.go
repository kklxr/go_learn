// 官方标题：单文件
// 来源：https://gin-gonic.com/zh-cn/docs/routing/upload-file/single-file/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
// 学习目标：用 FormFile 接收并保存单文件
// 前置知识：字段名必须是 file
// 易错点：必须清理客户端文件名
// 官方讲解重述：FormFile 获取文件头，SaveUploadedFile 保存；超出内存阈值的部分进入临时文件。
// 【新手理解】先观察请求进入哪个路由，再看 gin.Context 如何取值和写响应。
// 【为什么】示例保留官方标识符、路由和响应，便于逐行对照官网。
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
