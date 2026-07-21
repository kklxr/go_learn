// ============================================================
// 04 | sync 包（WaitGroup / Mutex / Once）
// ------------------------------------------------------------
// 学习目标：
//   1. 能用 WaitGroup 等待一组 goroutine 全部结束
//   2. 能用 Mutex 保护共享变量，理解竞态是什么
//   3. 知道 Prefer channel 通信；共享内存时才上锁
// 前端类比：几乎没有对等物（单线程少抢同一变量）；
//           WaitGroup ≈ Promise.all 等全部完成
// 要点：
//   - WaitGroup: Add / Done / Wait；Done 常用 defer
//   - Mutex / RWMutex：临界区加锁；锁粒度尽量小
//   - Once：全局初始化只执行一次（单例懒加载）
//   - 【易错】Add 必须在 Wait 之前、最好在启动 goroutine 之前调用
//   - 口号：Don't communicate by sharing memory; share memory by communicating
// 企业用途：并发写 map 前加锁；批量任务收尾；配置懒加载 Once
// 运行：go run 04_sync.go
// ============================================================

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// ========== 1. WaitGroup：等全部干完 ==========
	// 【对比前端】Promise.all([...])；但要手动 Add/Done
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1) // 【关键】先 Add 再 go，避免竞态少算
		go func(id int) {
			defer wg.Done() // 【关键】无论成功失败都 Done
			time.Sleep(50 * time.Millisecond)
			fmt.Println("task", id, "done")
		}(i)
	}
	wg.Wait()
	fmt.Println("all tasks finished")

	// ========== 2. Mutex：保护共享状态 ==========
	// 【易错】多 goroutine 同时写 counter 无锁 → data race（结果错乱）
	var (
		mu      sync.Mutex
		counter int
	)
	var wg2 sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			mu.Lock()
			counter++ // 临界区：同一时刻只有一个 goroutine
			mu.Unlock()
		}()
	}
	wg2.Wait()
	fmt.Println("counter =", counter) // 期望 1000

	// RWMutex：读多写少时，RLock 可并发读（本课点到）
	var rw sync.RWMutex
	cache := map[string]string{"a": "1"}
	rw.RLock()
	_ = cache["a"]
	rw.RUnlock()

	// ========== 3. Once：只执行一次 ==========
	var once sync.Once
	initCfg := func() {
		fmt.Println("init config once")
	}
	once.Do(initCfg)
	once.Do(initCfg) // 第二次不会再执行

	// ========== 4. 何时用 sync，何时用 channel ==========
	// - 传递结果、流水线、退出信号 → channel / select / context
	// - 多个 goroutine 必须改同一块内存（计数器、本地 cache）→ Mutex
	// - 等一堆任务结束 → WaitGroup（也可用 channel 收集，但 WG 更直接）

	fmt.Println("04 | sync 完成")
}
