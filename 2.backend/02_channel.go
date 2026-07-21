// ============================================================
// 02 | channel（协程间的类型化管道）
// ------------------------------------------------------------
// 学习目标：
//   1. 能创建无缓冲/有缓冲 channel，并正确 send / receive
//   2. 理解阻塞规则、close、range 读到关闭为止
//   3. 知道「只关闭一次、通常由发送方关闭」
// 前端类比：有点像带类型的消息队列 / EventEmitter；
//           不像：接收端会阻塞等待，不是随便 on 一下就过
// 要点：
//   - make(chan T) 无缓冲：收发必须同时就绪（同步会面）
//   - make(chan T, n) 有缓冲：缓冲区未满可先发，未空可先收
//   - ch <- v 发送；v := <-ch 接收；close(ch) 关闭
//   - 【易错】向已关闭 channel 发送会 panic；重复 close 会 panic
//   - 单向 channel：chan<- T 只发 / <-chan T 只收（函数签名里约束角色）
// 企业用途：请求处理结果回传、限流队列、流水线各阶段解耦
// 运行：go run 02_channel.go
// ============================================================

package main

import "fmt"

func main() {
	// ========== 1. 无缓冲 channel（同步）==========
	// 【关键】无缓冲：发送方会阻塞，直到有人接收（反之亦然）
	done := make(chan string)
	go func() {
		done <- "work finished" // 发送；若 main 还没接收，这里堵住
	}()
	msg := <-done // 接收；若子 goroutine 还没发送，这里堵住
	fmt.Println("unbuffered:", msg)

	// ========== 2. 有缓冲 channel ==========
	// 缓冲区大小为 2：可以连续发 2 个而不阻塞
	buf := make(chan int, 2)
	buf <- 1
	buf <- 2
	// buf <- 3 // 再发会阻塞（缓冲区满且无人接收）
	fmt.Println("buffered recv:", <-buf, <-buf)

	// ========== 3. 关闭与 range【关键】==========
	// 【对比前端】不像 EventEmitter 无限听；关闭表示「不会再有新数据」
	jobs := make(chan int, 3)
	jobs <- 10
	jobs <- 20
	jobs <- 30
	close(jobs) // 发送方关闭

	// range 会一直接收，直到 channel 关闭且读完
	for j := range jobs {
		fmt.Println("job:", j)
	}

	// 接收已关闭的空 channel：得到零值，ok=false
	v, ok := <-jobs
	fmt.Println("after close:", v, ok) // 0 false

	// ========== 4. 单向 channel（API 约束）==========
	ch := make(chan string, 1)
	go onlySend(ch) // 传入后只能发
	fmt.Println("from onlySend:", <-ch)

	// ========== 5. 常见死锁提示【易错】==========
	// 在同一个 goroutine 里对无缓冲 channel 先发后收（或反过来无对手）→ deadlock
	// 正确：一边在别的 goroutine，或改用有缓冲且不超量

	fmt.Println("02 | channel 完成")
}

// onlySend 签名限制：只能往 ch 发送，不能接收（编译期约束）
func onlySend(ch chan<- string) {
	ch <- "ping"
	// <-ch // 编译错误
}
