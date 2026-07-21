// ============================================================
// 05 | context（取消、超时、请求级上下文）—— 后端精髓
// ------------------------------------------------------------
// 学习目标：
//   1. 能用 WithCancel / WithTimeout 创建可取消的上下文
//   2. 养成「函数第一个参数传 ctx」并向下传递的习惯
//   3. 会在 select 里监听 ctx.Done()，避免 goroutine 泄漏
// 前端类比：AbortController + 请求超时；
//           不像：几乎每个后端调用链都要传，是惯例不是可选项
// 要点：
//   - context.Background() 根；TODO() 仅占位（别用于生产逻辑）
//   - WithCancel / WithTimeout / WithDeadline / WithValue
//   - cancel 要 defer；超时后 ctx.Err() 为 context.DeadlineExceeded
//   - WithValue 只放请求域元数据（trace id），别当可选参数袋
//   - 【关键】派生 context 取消会向下传播；父取消则子全部取消
// 企业用途：HTTP 请求超时、下游调用取消、避免请求堆积拖垮服务
// 运行：go run 05_context.go
// ============================================================

package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// ========== 1. WithCancel：手动取消 ==========
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // 【关键】释放资源；重复调用 cancel 安全

	go func(ctx context.Context) {
		select {
		case <-time.After(2 * time.Second):
			fmt.Println("work finished normally")
		case <-ctx.Done():
			// 【对比前端】像 signal.aborted
			fmt.Println("work canceled:", ctx.Err())
		}
	}(ctx)

	time.Sleep(50 * time.Millisecond)
	cancel() // 通知下游停工
	time.Sleep(50 * time.Millisecond)

	// ========== 2. WithTimeout：截止时间【关键】==========
	ctx2, cancel2 := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel2()

	err := slowCall(ctx2)
	fmt.Println("slowCall result:", err)

	// ========== 3. 向下传递：调用链统一听同一个 ctx ==========
	ctx3, cancel3 := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel3()
	fmt.Println("pipeline:", runPipeline(ctx3))

	// ========== 4. WithValue：慎用 ==========
	// 适合：trace-id、request-id；不适合：传业务必填参数（破坏类型安全）
	type key string
	const traceKey key = "trace-id"
	ctx4 := context.WithValue(context.Background(), traceKey, "req-001")
	fmt.Println("trace:", ctx4.Value(traceKey))

	fmt.Println("05 | context 完成")
}

// slowCall 模拟下游：必须尊重 ctx
func slowCall(ctx context.Context) error {
	select {
	case <-time.After(200 * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err() // 通常是 context.DeadlineExceeded 或 Canceled
	}
}

// runPipeline 演示：父超时 → 子步骤一起停
func runPipeline(ctx context.Context) string {
	if err := step(ctx, "A", 40*time.Millisecond); err != nil {
		return "fail A: " + err.Error()
	}
	if err := step(ctx, "B", 40*time.Millisecond); err != nil {
		return "fail B: " + err.Error()
	}
	if err := step(ctx, "C", 40*time.Millisecond); err != nil {
		return "fail C: " + err.Error()
	}
	return "all ok"
}

func step(ctx context.Context, name string, d time.Duration) error {
	select {
	case <-time.After(d):
		fmt.Println(" step", name, "ok")
		return nil
	case <-ctx.Done():
		return fmt.Errorf("%s canceled: %w", name, ctx.Err())
	}
}
