package main

/*
官方标题：JSONP
来源：https://gin-gonic.com/zh-cn/docs/rendering/jsonp/
同步日期：2026-07-22
适用版本：Gin v1.12.0
学习目标：理解 JSONP 如何用 JavaScript 回调支持旧式跨域读取。
前置知识：查询参数、同源策略、JavaScript 函数调用。
易错点：JSONP 是遗留技术且只适合 GET；现代项目优先 CORS；只应用于非敏感只读数据。

官方讲解重述：c.JSONP 会读取 callback 查询参数，将 JSON 包进函数调用并返回 JavaScript；无 callback 时行为接近普通 JSON。Gin 会清理回调名，但 JSONP 端点仍可被任意网页加载。
【新手理解】普通 JSON 是“数据”，JSONP 是“调用某个函数的数据脚本”，二者不能混为一谈。
*/

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/JSONP", func(c *gin.Context) {
		data := map[string]interface{}{"foo": "bar"}
		// 回调名称从查询字符串读取，例如：
		// GET /JSONP?callback=x
		// 输出：x({"foo":"bar"});
		c.JSONP(http.StatusOK, data)
	})

	// 监听并在 0.0.0.0:8080 上启动服务。
	router.Run(":8080")
}

/*
测试：go run 03_JSONP.go
curl "http://localhost:8080/JSONP?callback=handleData"
预期：handleData({"foo":"bar"});，状态码 200，Content-Type 为 application/javascript。
curl "http://localhost:8080/JSONP"
预期：{"foo":"bar"}。
常见失败：将 callback 当作服务端函数；它实际在浏览器端执行。
小练习：换一个合法 callback 名称，并用 -i 对比 Content-Type。
官方内容核对：1 个代码块、全部原注释、2 条官方 curl、输出和 XSS 警告均已落地。
*/
