// ============================================================
// 03 | select 语句使得一个 goroutine 可以等待多个通信操作。select 会阻塞，直到其中的某个 case 可以继续执行
// ------------------------------------------------------------
// 学习目标：
//   1. 能用 select 同时等待多个 channel 操作
//   2. 会写超时（time.After）与非阻塞（default）模式
//   3. 理解「随机选就绪 case」，避免依赖固定优先级
// 前端类比：Promise.race / AbortSignal 竞速；
//           更强：可同时处理发送与接收、可循环 select
// 要点：
//   - select 的 case 都是通信操作（<-ch 或 ch<-）
//   - 多个 case 同时就绪时，随机挑一个（防饥饿）
//   - default：当前无人就绪则立刻走，实现非阻塞尝试
//   - 超时：case <-time.After(d)
// 企业用途：等结果 / 等取消 / 等超时 三选一；心跳与退出信号并存
// 运行：go run 03_select.go
// ============================================================

package main

import (
	"fmt"
	"time"
)

func main() {
	// ========== 1. 基本 select：谁先到用谁 ==========
	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)

	go func() {
		time.Sleep(50 * time.Millisecond)
		ch1 <- "from ch1"
	}()
	go func() {
		time.Sleep(80 * time.Millisecond)
		ch2 <- "from ch2"
	}()

	// 等其中一个
	select {
	case m := <-ch1:
		fmt.Println("got:", m)
	case m := <-ch2:
		fmt.Println("got:", m)
	}

	// ========== 2. 超时套路【关键】==========
	// 【对比前端】类似 Promise.race([fetch, timeout])
	slow := make(chan string)
	go func() {
		time.Sleep(200 * time.Millisecond)
		slow <- "too late maybe"
	}()

	select {
	case m := <-slow:
		fmt.Println("slow ok:", m)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("timeout: 100ms")
	}

	// ========== 3. default：非阻塞尝试 ==========
	idle := make(chan int)
	select {
	case v := <-idle:
		fmt.Println("unexpected:", v)
	default:
		fmt.Println("default: no message yet, continue")
	}

	// 非阻塞发送
	out := make(chan int, 1)
	select {
	case out <- 42:
		fmt.Println("nonblock send ok")
	default:
		fmt.Println("send would block")
	}

	// ========== 4. 循环 select：事件循环心智 ==========
	// 后端常在 for { select { ... } } 里同时听「数据」和「退出」
	quit := make(chan struct{})
	tick := time.NewTicker(40 * time.Millisecond)
	defer tick.Stop()

	go func() {
		time.Sleep(100 * time.Millisecond)
		close(quit) // 用关闭广播「退出」
	}()

	for {
		select {
		case t := <-tick.C:
			fmt.Println("tick:", t.Format("15:04:05.000"))
		case <-quit:
			fmt.Println("quit signal")
			fmt.Println("03 | select 完成")
			return
		}
	}
}
