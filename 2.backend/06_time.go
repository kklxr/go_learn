// ============================================================
// 06 | time（时间、定时器，常与 select/context 组合）
// ------------------------------------------------------------
// 学习目标：
//   1. 熟练 Duration 与常见时间运算（Add/Sub/Before）
//   2. 会用 Timer / Ticker，并知道 Stop / Reset 的注意点
//   3. 能把 time.After / Ticker 放进 select 做调度
// 前端类比：Date + setTimeout/setInterval；
//           后端更强调截止时间、退避、心跳间隔
// 要点：
//   - time.Now / Parse / Format；Duration：time.Second 等
//   - Timer 一次性；Ticker 周期性（用完 defer Stop）
//   - time.After 方便但循环里慎用（每次创建 Timer，可能堆积）
//   - 【易错】从 channel 读到的是 Time 值，不是「空信号」本身
// 企业用途：超时、重试间隔、心跳、限流窗口
// 运行：go run 06_time.go
// ============================================================

package main

import (
	"fmt"
	"time"
)

func main() {
	// ========== 1. 时间与时长 ==========
	now := time.Now()
	fmt.Println("now:", now)
	fmt.Println("now:", now.Format(time.RFC3339))
	fmt.Println("unix:", now.Unix())

	d := 150 * time.Millisecond
	later := now.Add(d)
	// 现在是否在 later 之前
	fmt.Println("after 150ms?", time.Now().Before(later))
	fmt.Println("sub:", time.Since(now)) // 等价 Now().Sub(now)

	// 解析：布局必须用 Go 的参考时间 2006-01-02 15:04:05
	t, err := time.Parse("2006-01-02", "2026-07-20")
	if err != nil {
		panic(err)
	}
	fmt.Println("parsed:", t.Format("2006/01/02"))

	// ========== 2. Timer：一次性 ==========
	timer := time.NewTimer(60 * time.Millisecond)
	<-timer.C
	fmt.Println("timer fired")

	// 若提前 Stop：返回是否成功停掉（已触发则 false）
	timer2 := time.NewTimer(time.Second)
	if timer2.Stop() {
		fmt.Println("timer2 stopped before fire")
	}

	// ========== 3. Ticker：周期性【关键】==========
	ticker := time.NewTicker(40 * time.Millisecond)
	defer ticker.Stop() // 【易错】忘记 Stop 可能泄漏

	count := 0
	for t := range ticker.C {
		count++
		fmt.Println("tick", count, t.Format("15:04:05.000"))
		if count >= 3 {
			break
		}
	}

	// ========== 4. 与 select 组合（调度心智）==========
	done := make(chan struct{})
	go func() {
		time.Sleep(90 * time.Millisecond)
		close(done)
	}()

	heartbeat := time.NewTicker(30 * time.Millisecond)
	defer heartbeat.Stop()
	for {
		select {
		case <-heartbeat.C:
			fmt.Println("heartbeat")
		case <-done:
			fmt.Println("06 | time 完成")
			return
		}
	}
}
