// 官方标题：安全最佳实践（HTTPS 和 TLS）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/security-guide/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：使用 Gin autotls 通过 Let's Encrypt 自动获取证书并提供 HTTPS。
// 前置知识：了解域名 DNS、80/443 端口和 TLS 证书。
// 易错点：example.com 只是占位域名；本例不能直接在本机成功申请证书。HSTS 开启后浏览器会拒绝降级到 HTTP。
//
// 官方讲解重述：生产 Gin 应用应通过 HTTPS 提供流量，可用 autotls 自动申请和续期证书；
// HTTPS 应与 Strict-Transport-Security 配合，防止协议降级。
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
