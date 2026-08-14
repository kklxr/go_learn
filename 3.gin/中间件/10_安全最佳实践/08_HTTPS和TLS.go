/*
本节：HTTPS 和 TLS

学什么
  用 autotls.Run 把 Gin 引擎跑在自动申请证书的 HTTPS 上。

语法
  r := gin.Default()
  r.GET("/", func(c *gin.Context) { c.String(200, "HTTPS is running") })
  log.Fatal(autotls.Run(r, "example.com"))

掌握
  1. autotls.Run 接收 *gin.Engine 和域名
  2. 证书由 Let's Encrypt 自动申请/续期
  3. example.com 是占位，必须换成你自己的公网域名

关键点
  - 本机/内网域名申请会失败，这不是路由写错
  - Run 失败用 log.Fatal 直接退出

对照：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
*/
package main

import (
	"log"

	"github.com/gin-gonic/autotls"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// 【为便于运行补充】官网用“... routes ...”占位，这里仅提供一个健康检查路由。
	r.GET("/", func(c *gin.Context) { c.String(200, "HTTPS is running") })

	log.Fatal(autotls.Run(r, "example.com"))
}

/*
测试（需要真实公网域名）：
官方代码依赖与运行形式：
  go get github.com/gin-gonic/autotls
  go run 08_HTTPS和TLS.go

预期：只有把 example.com 换成你拥有且已解析到当前公网服务器的域名，并满足证书签发条件后才能启动。
常见失败：本机、内网域名、端口不可达或 DNS 未生效都会使证书申请失败；本任务按要求未修改 go.mod。
小练习：阅读官方“支持 Let's Encrypt”页面，列出上线前需要满足的网络与域名条件。
*/
