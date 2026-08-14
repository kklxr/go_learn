/*
本节：模式比较与测试说明

学什么
  对照三种注入写法，并用 gin.New + ServeHTTP 做手工测试思路。

语法
  router := gin.New()
  router.GET("/users/:id", GetUserHandler(db))
  w := httptest.NewRecorder()
  req, _ := http.NewRequest("GET", "/users/1", nil)
  router.ServeHTTP(w, req)

掌握
  1. 闭包/结构体把依赖当参数或字段，编译期就能发现类型错误
  2. 中间件注入靠字符串键和断言，错了运行时才 panic
  3. 测试时用 New（不要 Default）再 ServeHTTP，不真听端口

关键点
  - GetUserHandler(db) 是闭包工厂调用，漏掉 (db) 无法注册
  - 本课不写 _test.go，上面语法只在文末注释里，不能 go test

对照：https://gin-gonic.com/zh-cn/docs/middleware/dependency-injection/
*/
package main

/*
官网“使用依赖注入进行测试”代码块（英文注释已翻译；仅供阅读，不作为 Go 自动测试执行）：

func TestGetUser(t *testing.T) {
	// 准备测试数据库或 mock。
	db := setupTestDB(t)

	router := gin.New()
	router.GET("/users/:id", GetUserHandler(db)) // 闭包模式。

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/users/1", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
}

模式比较：
  闭包：编译时类型安全，容易 mock，适合小型应用和少量依赖。
  结构体：编译时类型安全，容易 mock，适合中大型应用。
  中间件：运行时类型断言，可测试性中等，适合横切关注点和共享状态。

阅读验证：
  gofmt -w 04_模式比较与测试说明.go
  对照 01、02、03 三个示例，定位依赖分别从闭包参数、结构体字段和 gin.Context 进入处理函数的位置。

预期：能解释为何闭包和结构体错误更容易在编译期暴露，而字符串键错误只能运行时发现。
常见失败：把“依赖注入”等同于必须使用大型 DI 框架；Go 通常用显式构造、闭包和结构体即可。
小练习：为邮件服务定义一个最小 interface，并分别设计闭包和 App 结构体两种注入方式。
*/
