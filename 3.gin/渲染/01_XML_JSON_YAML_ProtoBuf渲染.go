package main

/*
官方标题：XML/JSON/YAML/ProtoBuf 渲染
来源：https://gin-gonic.com/zh-cn/docs/rendering/rendering/
同步日期：2026-07-22
适用版本：Gin v1.12.0

学习目标：理解 Gin 如何把 Go 值序列化成 JSON、XML、YAML 与 ProtoBuf 响应。
前置知识：HTTP 状态码、结构体、map、JSON tag。
易错点：ProtoBuf 是二进制，不能按普通文本判断结果；json tag 只改变带标签字段的 JSON 名称。

官方讲解重述：四种方法都接收“状态码 + 数据”。Gin 负责序列化、写响应体并设置 Content-Type。
JSON 适合浏览器和 REST API；XML 常见于旧企业系统；YAML 常见于配置工具；ProtoBuf 适合共享 schema 的高性能服务通信。
【新手理解】处理函数是在决定“回什么数据”；c.JSON/c.XML 等是在决定“用什么包装格式寄出去”。
*/

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/testdata/protoexample"
)

func main() {
	router := gin.Default()

	// gin.H 是 map[string]interface{} 的快捷写法。
	router.GET("/someJSON", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "hey", "status": http.StatusOK})
	})

	router.GET("/moreJSON", func(c *gin.Context) {
		// 也可以使用结构体。
		var msg struct {
			Name    string `json:"user"`
			Message string
			Number  int
		}
		msg.Name = "Lena"
		msg.Message = "hey"
		msg.Number = 123
		// 注意：msg.Name 在 JSON 中会变成 "user"。
		// 输出：{"user":"Lena","Message":"hey","Number":123}
		c.JSON(http.StatusOK, msg)
	})

	router.GET("/someXML", func(c *gin.Context) {
		c.XML(http.StatusOK, gin.H{"message": "hey", "status": http.StatusOK})
	})

	router.GET("/someYAML", func(c *gin.Context) {
		c.YAML(http.StatusOK, gin.H{"message": "hey", "status": http.StatusOK})
	})

	router.GET("/someProtoBuf", func(c *gin.Context) {
		reps := []int64{int64(1), int64(2)}
		label := "test"
		// protobuf 的具体定义位于 Gin 的 testdata/protoexample 中。
		data := &protoexample.Test{Label: &label, Reps: reps}
		// 注意：响应中的 data 会成为二进制数据。
		// 输出 protoexample.Test 经 protobuf 序列化后的数据。
		c.ProtoBuf(http.StatusOK, data)
	})

	// 监听并在 0.0.0.0:8080 上启动服务。
	router.Run(":8080")
}

/*
测试（先执行：go run 01_XML_JSON_YAML_ProtoBuf渲染.go）：
curl -i http://localhost:8080/someJSON
curl -i http://localhost:8080/moreJSON
curl -i http://localhost:8080/someXML
curl -i http://localhost:8080/someYAML
curl --output response.bin http://localhost:8080/someProtoBuf
预期：均为 200；Content-Type 分别对应 JSON、XML、YAML、ProtoBuf；moreJSON 的字段名为 user。
常见失败：浏览器显示 ProtoBuf 乱码不是错误，它本来就是二进制。
小练习：新增 /user，根据 format 查询参数返回 JSON 或 XML。
官方内容核对：1 个官方代码块、全部 7 处原注释、4 种渲染方式及格式用途均已落地。
*/
