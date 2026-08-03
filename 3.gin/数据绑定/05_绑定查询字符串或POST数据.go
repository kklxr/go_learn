/*
官方标题：绑定查询字符串或 POST 数据
来源：https://gin-gonic.com/zh-cn/docs/binding/bind-query-or-post/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：用同一处理函数按方法和 Content-Type 自动绑定 query、表单或 JSON。
前置知识：GET/POST、Content-Type、Go 时间格式。
易错点：time_format 不是 YYYY-MM-DD；Go 固定用 2006-01-02。time_utc:"1" 令结果为 UTC。

官方讲解重述：GET 时 ShouldBind 读取 query；POST/PUT 时根据 Content-Type 选择 JSON、XML、
urlencoded 或 multipart。绑定后都进入同一 startPage，减少手工分支。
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
