// 官方标题：安全最佳实践（可信代理）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：只信任已知反向代理提供的客户端 IP 请求头。
// 前置知识：了解反向代理、X-Forwarded-For 和 CIDR。
// 易错点：信任所有代理会让攻击者伪造客户端 IP，从而绕过限流或 IP 访问控制；必须处理 SetTrustedProxies 的错误。
//
// 官方讲解重述：应用位于代理或负载均衡器后时，应显式告诉 Gin 哪些代理可信。官方代码块只给
// SetTrustedProxies 调用，下面保留该调用并补充最小服务。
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
