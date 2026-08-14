/*
本节：绑定查询字符串或 POST 数据

学什么
  同一 handler 用 ShouldBind：GET 读 query，POST 按 Content-Type 读表单或 JSON。

语法
  Birthday time.Time `form:"birthday" time_format:"2006-01-02" time_utc:"1"`
  err := c.ShouldBind(&person)

掌握
  1. GET 时 ShouldBind 读查询字符串；POST 时按 Content-Type 选绑定器
  2. time_format 必须用 Go 参考时间 2006-01-02
  3. time_utc:"1" 把解析结果定为 UTC

关键点
  - 日期写成 YYYY-MM-DD 作为格式串会解析失败
  - JSON 漏 Content-Type 会当表单绑，birthday 对不上

对照：https://gin-gonic.com/zh-cn/docs/binding/bind-query-or-post/
*/
package main

import (
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"time"
)

type Person struct {
	Name     string    `form:"name"`
	Address  string    `form:"address"`
	Birthday time.Time `form:"birthday" time_format:"2006-01-02" time_utc:"1"`
}

func main() {
	route := gin.Default()
	route.GET("/testing", startPage)
	route.POST("/testing", startPage)
	route.Run(":8085")
}

func startPage(c *gin.Context) {
	var person Person
	if err := c.ShouldBind(&person); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	log.Printf("Name: %s, Address: %s, Birthday: %s\n", person.Name, person.Address, person.Birthday)
	c.JSON(http.StatusOK, gin.H{"name": person.Name, "address": person.Address, "birthday": person.Birthday})
}

/*
官方测试（go run 05_绑定查询字符串或POST数据.go）：
curl "http://localhost:8085/testing?name=appleboy&address=xyz&birthday=1992-03-15"
curl -X POST http://localhost:8085/testing -d "name=appleboy&address=xyz&birthday=1992-03-15"
curl -X POST http://localhost:8085/testing -H "Content-Type: application/json" -d "{\"name\":\"appleboy\",\"address\":\"xyz\",\"birthday\":\"1992-03-15\"}"
预期均为 HTTP 200，birthday 为 1992-03-15T00:00:00Z。常见失败：日期格式错误，或 JSON 漏 Content-Type。
小练习：增加 XML 请求并观察同一 handler 的结果。
*/
