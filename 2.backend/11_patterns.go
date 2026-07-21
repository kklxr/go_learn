// ============================================================
// 11 | 并发模式（worker pool / fan-in / 防泄漏）
// ------------------------------------------------------------
// 学习目标：
//   1. 能手写固定数量 worker 的任务池（控制并发度）
//   2. 理解 fan-out / fan-in：发散干活、汇聚结果
//   3. 能识别并避免 goroutine 泄漏（无人接收、不听取消）
// 前端类比：批量 Promise.all，但要自己限制「同时进行几个」；
//           泄漏 ≈ 一直 pending 的 Promise 占着资源
// 要点：
//   - worker pool：jobs 通道投递，固定 N 个 worker 消费
//   - 用 context 取消整批；用 WaitGroup 等 worker 退出
//   - 【易错】往无缓冲 channel 发结果却无人收 → 发送方永久阻塞（泄漏）
//   - 排查：go test -race；看是否每个 go 都有退出条件
// 企业用途：批量调下游、爬虫/导入任务、限流并发
// 运行：go run 11_patterns.go
// ============================================================

package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	// ========== 1. Worker Pool【关键】==========
	// 10 个任务，最多 3 个同时跑（控制打爆下游）
	jobs := make(chan int, 10)
	results := make(chan string, 10)

	var wg sync.WaitGroup
	workerN := 3
	for w := 1; w <= workerN; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for job := range jobs { // jobs 关闭后 range 结束，worker 退出
				time.Sleep(30 * time.Millisecond)
				results <- fmt.Sprintf("worker%d-job%d", id, job)
			}
		}(w)
	}

	for j := 1; j <= 10; j++ {
		jobs <- j
	}
	close(jobs) // 【关键】关闭 jobs，让 worker 的 range 结束

	go func() {
		wg.Wait()
		close(results) // 所有 worker 结束后再关 results
	}()

	for r := range results {
		fmt.Println("result:", r)
	}

	// ========== 2. Fan-out / Fan-in + context ==========
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	out := fanIn(ctx, fanOut(ctx, []int{1, 2, 3, 4}...)...)
	for v := range out {
		fmt.Println("fan-in:", v)
	}

	// ========== 3. 泄漏反例 vs 正确写法【易错】==========
	// 反例心智（不要学着用）：
	//   go func() { ch <- 1 }()  // 若永远没人 <-ch，这个 goroutine 卡住
	// 正确：带 default / 缓冲 / 或听 ctx.Done()
	demoNoLeak()

	fmt.Println("11 | patterns 完成")
}

// fanOut：每个输入一个 goroutine（发散）
func fanOut(ctx context.Context, nums ...int) []<-chan string {
	chs := make([]<-chan string, 0, len(nums))
	for _, n := range nums {
		ch := make(chan string, 1)
		chs = append(chs, ch)
		go func(n int) {
			defer close(ch)
			select {
			case <-ctx.Done():
				return
			case <-time.After(20 * time.Millisecond):
				ch <- fmt.Sprintf("done-%d", n)
			}
		}(n)
	}
	return chs
}

// fanIn：多个 channel 汇入一个（汇聚）
func fanIn(ctx context.Context, channels ...<-chan string) <-chan string {
	out := make(chan string)
	var wg sync.WaitGroup
	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan string) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case v, ok := <-c:
					if !ok {
						return
					}
					select {
					case out <- v:
					case <-ctx.Done():
						return
					}
				}
			}
		}(ch)
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// demoNoLeak：发送时也可被取消，避免卡死
func demoNoLeak() {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	ch := make(chan int) // 无缓冲，且故意无人一直接收
	go func() {
		select {
		case ch <- 1:
			fmt.Println("sent ok")
		case <-ctx.Done():
			fmt.Println("send aborted (no leak):", ctx.Err())
		}
	}()

	time.Sleep(80 * time.Millisecond) // 等超时取消
}
