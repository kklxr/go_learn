/*
本节：XML/JSON/YAML/ProtoBuf 渲染

学什么
  用同一套「状态码 + 数据」把 Go 值序列化成 JSON、XML、YAML 或 ProtoBuf。

语法
  c.JSON(http.StatusOK, gin.H{"message": "hey", "status": http.StatusOK})
  c.JSON(http.StatusOK, msg)   // 结构体；json tag 改 JSON 字段名
  c.XML(http.StatusOK, gin.H{...})
  c.YAML(http.StatusOK, gin.H{...})
  c.ProtoBuf(http.StatusOK, data)

掌握
  1. 四种方法签名相同：状态码 + 可序列化值
  2. gin.H 是 map[string]interface{} 的快捷写法
  3. json tag 只改带标签字段的 JSON 名

关键点
  - ProtoBuf 是二进制，不能当普通文本看
  - json:"user" 只作用于 JSON，不改 XML/YAML 字段名

对照：https://gin-gonic.com/zh-cn/docs/rendering/rendering/
*/
package main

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
