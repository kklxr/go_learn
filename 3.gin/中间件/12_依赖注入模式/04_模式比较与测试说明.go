// 官方标题：依赖注入模式（模式比较与测试说明）
// 来源 URL：https://gin-gonic.com/zh-cn/docs/middleware/dependency-injection/
// 同步日期：2026-07-22
// 适用版本：Gin v1.12.0
//
// 学习目标：比较三种注入模式，并理解如何把真实依赖替换为测试替身。
// 前置知识：了解 httptest、测试数据库/mock，以及前面三个示例。
// 易错点：本项目要求不写 Go 自动测试，因此官网测试代码块只作为注释完整保留，不创建 _test.go。
//
// 官方讲解重述：闭包与结构体都具备编译时类型安全，容易替换测试依赖；闭包适合依赖较少的
// 小应用，结构体适合中大型应用。中间件注入适合横切状态，但类型检查发生在运行时。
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
