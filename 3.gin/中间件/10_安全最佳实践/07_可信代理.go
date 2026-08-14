/*
本节：可信代理

学什么
  用 SetTrustedProxies 限制谁能影响 c.ClientIP()。

语法
  router := gin.Default()
  if err := router.SetTrustedProxies([]string{"10.0.0.1", "192.168.1.0/24"}); err != nil {
    log.Fatal(err)
  }
  c.JSON(200, gin.H{"client_ip": c.ClientIP()})

掌握
  1. 只把已知反向代理 IP/CIDR 放进列表
  2. ClientIP 根据可信代理决定是否信 X-Forwarded-For
  3. SetTrustedProxies 返回 error，要处理

关键点
  - 本机不在列表时，伪造的 X-Forwarded-For 不会变成 ClientIP
  - 列表写成 0.0.0.0/0 等于谁都能声明客户端 IP

对照：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
*/
package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

func main() { // 【为便于运行补充】
	router := gin.Default()

	// 只信任已知代理地址。
	if err := router.SetTrustedProxies([]string{"10.0.0.1", "192.168.1.0/24"}); err != nil {
		log.Fatal(err) // 【为便于运行补充】官网片段未展示错误处理。
	}

	router.GET("/ip", func(c *gin.Context) {
		c.JSON(200, gin.H{"client_ip": c.ClientIP()})
	})
	router.Run()
}

/*
测试：
  go run 07_可信代理.go
  curl -i -H "X-Forwarded-For: 1.2.3.4" http://localhost:8080/ip

预期：来自本机且本机不在可信代理列表时，伪造的 X-Forwarded-For 不应被当作可信客户端 IP。
常见失败：把 0.0.0.0/0 加入信任列表，相当于任何来源都能声明自己是谁。
小练习：将本机代理地址加入列表后再次测试，并说明为什么生产值应来自部署拓扑。
*/
