// ============================================================
// 01 | goroutine（轻量并发单元）
// ------------------------------------------------------------
// 学习目标：
//   1. 能用 go 关键字启动 goroutine，并理解它与 OS 线程的差别
//   2. 知道 main 结束会干掉所有未完成的 goroutine（生命周期）
//   3. 能用 time.Sleep / channel（下课）等待子任务结束
// 前端类比：像开很多「后台任务」，但比 Promise 更接近真并行；
//           不像前端：不是单线程事件循环里的回调排队
// 要点：
//   - go f() / go func(){}()：启动即异步，不阻塞当前语句之后的代码
//   - goroutine 栈很小（约 2KB 起），可开成千上万个
//   - main goroutine 退出 = 进程退出，其它 goroutine 可能被直接掐掉
//   - 【易错】在循环里 go func(){ 用 i } 要小心变量捕获（Go1.22+ 已改善）
// 企业用途：一个请求开若干并发子任务（查库+调下游+写缓存）
// 运行：go run 01_goroutine.go
// ============================================================

package main

import (
	"fmt"
	"time"
)

func worker(id int) {
	// 模拟一点耗时工作
	fmt.Printf("worker %d start\n", id)
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("worker %d done\n", id)
}

func main() {
	// ========== 1. 启动 goroutine ==========
	// 【关键】go 后面必须是函数调用；启动后立刻往下执行，不等待 worker 结束
	// 【对比前端】类似 fire-and-forget 的异步任务，但调度在 Go runtime，可多核并行
	go worker(1)
	go worker(2)
	go worker(3)

	// 匿名函数也行（最常见写法）
	go func(msg string) {
		fmt.Println("anon:", msg)
	}("hello")

	// ========== 2. main 必须「等到」子任务（本课用 Sleep 凑合）==========
	// 【易错】若这里立刻 return，上面的 worker 往往打印不全甚至完全看不到
	// 正确等待方式下节用 channel / 再后面用 WaitGroup / context
	fmt.Println("main: waiting...")
	// time.Sleep(300 * time.Millisecond)
	fmt.Println("main: exit")

	// ========== 3. 循环里启动（变量捕获）==========
	// Go 1.22+：每次迭代的 i 是新变量，下面写法安全
	// 旧版本或保险写法：显式把 i 作为参数传入，语义最清晰
	for i := 0; i < 3; i++ {
		go func(n int) {
			fmt.Println("loop worker:", n)
		}(i)
	}
	time.Sleep(100 * time.Millisecond)

	fmt.Println("01 | goroutine 完成")
}
