// ============================================================
// 07 | 函数：多返回值、defer、闭包
// 前端类比：多返回值 ≈ 元组；defer ≈ finally，但按栈延迟执行且更常用
// 要点：多返回值 / 命名返回 / 可变参数 / 函数类型 / 闭包 / defer 栈
// 运行：go run 07_functions.go
// ============================================================

package main

import "fmt"

func main() {
	// ========== 1. 基本函数与多返回值【关键】==========
	// 【对比前端】JS 只能返回一个值（常用对象/数组打包）；Go 原生多返回
	q, r := div(10, 3)
	fmt.Println("div:", q, r)

	// 忽略某个返回值
	q2, _ := div(9, 2)
	fmt.Println("only quot:", q2)

	// ========== 2. 命名返回值 ==========
	// 返回值可在签名中命名，函数体内可直接赋值，最后 return
	s, p := sumAndProd(2, 5)
	fmt.Println("named:", s, p)

	// ========== 3. 可变参数 ==========
	// 【对比前端】...args；在函数内类型是切片
	fmt.Println("sum:", sum(1, 2, 3, 4))
	nums := []int{10, 20}
	fmt.Println("sum slice:", sum(nums...)) // 展开切片

	// ========== 4. 函数是一等公民（可赋值、可传参）==========
	var op func(int, int) int
	op = add
	fmt.Println("op add:", op(1, 2))
	fmt.Println("apply:", apply(add, 3, 4))
	fmt.Println("apply:", apply(func(a, b int) int { return a * b }, 3, 4))

	// ========== 5. 闭包【关键】==========
	// 【对比前端】与 JS 闭包几乎同构：捕获外层变量
	next := counter()
	fmt.Println("counter:", next(), next(), next())

	// 【易错】循环里创建闭包时，注意捕获的是变量本身而非当时的值
	// Go 1.22+ 起每个迭代的 i 是新变量；老版本需注意。这里写安全写法：
	var funcs []func()
	for i := 0; i < 3; i++ {
		i := i // 显式 shadow，兼容所有版本心智
		funcs = append(funcs, func() { fmt.Print(i, " ") })
	}
	for _, f := range funcs {
		f()
	}
	fmt.Println()

	// ========== 6. defer：延迟执行【关键】==========
	// 常用于：关闭文件、解锁、收尾日志
	// 【对比前端】像 try/finally 的 finally，但更轻量、可叠多个
	deferDemo()

	// defer 参数立即求值；执行时机在函数返回前
	n := 1
	defer fmt.Println("defer 参数已求值:", n) // 打印 1，不是后面的 2
	n = 2
	fmt.Println("n now:", n)

	// defer 栈：后进先出 LIFO
	for i := 0; i < 3; i++ {
		defer fmt.Print("defer-stack ", i, " | ")
	}
	fmt.Println("准备返回，随后执行 defer 栈")

	fmt.Println("07 | 函数完成")
}

// div 返回商和余数
func div(a, b int) (int, int) {
	return a / b, a % b
}

// sumAndProd 命名返回值示例
func sumAndProd(a, b int) (sum int, prod int) {
	sum = a + b
	prod = a * b
	return // 裸 return：返回当前命名结果
}

// sum 可变参数：extra 类型为 []int
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func add(a, b int) int { return a + b }

func apply(f func(int, int) int, a, b int) int {
	return f(a, b)
}

// counter 返回一个闭包：每次调用内部计数 +1
func counter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func deferDemo() {
	fmt.Println("deferDemo: start")
	defer fmt.Println("deferDemo: deferred cleanup") // 在 return 前执行
	fmt.Println("deferDemo: work")
	defer fmt.Println("deferDemo: deferred cleanup2")
}
