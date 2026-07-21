// ============================================================
// 06 | 控制流：if / switch / for / range
// 前端类比：无 while；for...of ≈ range；switch 默认不穿透
// 要点：if 初始化语句；switch 无需 break；for 三种形态；range；goto 慎用
// 运行：go run 06_control_flow.go
// ============================================================

package main

import (
	"fmt"
	"time"
)

func main() {
	// ========== 1. if：可带初始化语句 ==========
	// 【对比前端】像 if (const x = ...) 但作用域更清晰：变量只在 if/else 内
	if x := 10; x > 5 {
		fmt.Println("if init: x>5, x=", x)
	} else {
		fmt.Println("else:", x) // x 在 else 也可见
	}
	// fmt.Println(x) // 编译错误：x 出了 if 作用域

	// 常见错误处理形态（后面 10 课展开）
	if n, ok := find(3); ok {
		fmt.Println("found:", n)
	}

	// ========== 2. switch：默认自动 break【关键】==========
	// 【对比前端】JS case 要手动 break；Go 默认不穿透
	day := 2
	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3, 4, 5: // 多值匹配
		fmt.Println("Wed~Fri")
	default:
		fmt.Println("other")
	}

	// 无条件 switch：等价于 switch true，适合清晰的多分支
	hour := time.Now().Hour()
	switch {
	case hour < 12:
		fmt.Println("上午")
	case hour < 18:
		fmt.Println("下午")
	default:
		fmt.Println("晚上")
	}

	// 需要穿透时显式 fallthrough（很少用）
	switch 1 {
	case 1:
		fmt.Print("fallthrough demo: A ")
		fallthrough
	case 2:
		fmt.Println("B")
	}

	// 类型 switch 见 09_interface.go

	// ========== 3. for：Go 唯一的循环关键字 ==========
	// 【对比前端】没有 while / do-while，全用 for

	// 形态 A：经典三段式
	for i := 0; i < 3; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()



	// 形态 B：条件循环（≈ while）
	n := 3
	for n > 0 {
		fmt.Print("n=", n, " ")
		n--
	}
	fmt.Println()

	// 形态 C：无限循环
	count := 0
	for {
		count++
		if count >= 3 {
			break // 跳出循环
		}
		if count == 1 {
			continue // 进入下一轮
		}
		fmt.Println("loop body count=", count)
	}

	// ========== 4. range：遍历切片 / 数组 / map / string / channel ==========
	// 【对比前端】for...of；但 range 切片返回的是 index, value
	nums := []string{"a", "b", "c"}
	for i, v := range nums {
		fmt.Printf("idx=%d val=%s\n", i, v)
	}

	// 只要索引
	for i := range nums {
		_ = i
	}

	// 只要值：用 _
	for _, v := range nums {
		_ = v
	}

	// 【易错】range 的 value 是拷贝；改 v 不会改原切片元素
	for _, v := range nums {
		v = "x" // 无效
		_ = v
	}
	fmt.Println("range 不改原切片:", nums)

	// 要改元素请用下标
	for i := range nums {
		nums[i] = nums[i] + "!"
	}
	fmt.Println("下标修改后:", nums)

	// range string → index(字节下标), rune
	for i, r := range "Go好" {
		fmt.Printf("  string range i=%d r=%c\n", i, r)
	}

}

func find(x int) (int, bool) {
	if x == 3 {
		return 3, true
	}
	return 0, false
}
