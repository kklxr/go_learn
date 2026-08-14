/*
本节：JSONP

学什么
  用 c.JSONP 把 JSON 包进 callback 函数调用，给旧式跨域 GET 用。

语法
  c.JSONP(http.StatusOK, data)
  // GET /JSONP?callback=x  →  x({"foo":"bar"});
  // 无 callback 时行为接近普通 JSON

掌握
  1. 回调名来自查询参数 callback，不是服务端函数
  2. 有 callback 时 Content-Type 为 JavaScript
  3. JSONP 只适合 GET，现代项目优先 CORS

关键点
  - 无 callback 时接近普通 JSON，不要假设一定包函数
  - JSONP 端点可被任意网页以 script 加载，不要放敏感数据

对照：https://gin-gonic.com/zh-cn/docs/rendering/jsonp/
*/
package main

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
