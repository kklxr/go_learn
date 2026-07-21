// ============================================================
// 02 | 变量、常量、零值、iota
// 前端类比：let/const；Go 没有 undefined，未赋值变量是「零值」
// 要点：var / := / 零值 / const / iota / 短声明作用域
// 运行：go run 02_variables_constants.go
// ============================================================

package main

import "fmt"

// 包级变量：可用 var，不能用 :=（:= 只允许在函数内）
var globalCount int = 0

// 包级常量
const AppName = "go_learn"

func main() {
	// ========== 1. 变量声明的三种写法 ==========
	// 【对比前端】JS 的 let x = 1；Go 更强调类型，但也有类型推断

	// 写法 A：完整声明（类型明确）
	var a int = 10

	// 写法 B：类型推断（由右侧决定类型）
	var b = 20 // int

	// 写法 C：短变量声明（函数内最常用）
	// 【关键】:= 要求至少有一个「新变量」在左侧
	c := 30

	fmt.Println("a,b,c =", a, b, c)

	// ========== 2. 零值（zero value）【关键】==========
	// 【对比前端】JS 未赋值是 undefined；Go 声明后一定有零值，不会是「未定义」
	var (
		zi int     // 0
		zf float64 // 0
		zb bool    // false
		zs string  // ""（空字符串，不是 null）
		zp *int    // nil（指针/切片/map/channel/函数/接口的零值）
	)
	fmt.Printf("零值: int=%d float=%v bool=%v string=%q ptr=%v\n", zi, zf, zb, zs, zp)

	// ========== 3. 多重赋值与交换 ==========
	x, y := 1, 2
	x, y = y, x // 无需临时变量
	fmt.Println("交换后 x,y =", x, y)

	// ========== 4. 短声明的「至少有一个新变量」规则【易错】==========
	name, err := "tom", error(nil) // 两个都是新变量，OK
	name, err2 := "jerry", error(nil)
	// 上面：name 已存在，但 err2 是新的 → 允许；name 会被重新赋值
	_ = name
	_ = err
	_ = err2

	// ========== 5. 常量 const ==========
	// 【对比前端】更像 TS 的 const，且编译期可知；不能取地址
	const Pi = 3.14159
	const (
		StatusOK       = 200
		StatusNotFound = 404
	)
	fmt.Println("Pi=", Pi, "AppName=", AppName, "status=", StatusOK)

	// ========== 6. iota：常量生成器【关键】==========
	// 【对比前端】类似枚举自增；每遇到一个 const() 块，iota 从 0 重新开始
	const (
		Sunday    = iota // 0
		Monday           // 1（隐式复用上一行表达式）
		Tuesday          // 2
		Wednesday        // 3
	)

	// 常用技巧：位标志
	const (
		ReadPermission  = 1 << iota // 1 << 0 = 1
		WritePermission             // 1 << 1 = 2
		ExecPermission              // 1 << 2 = 4
	)

	fmt.Println("weekday:", Sunday, Monday, Tuesday, Wednesday)
	fmt.Println("perm bits:", ReadPermission, WritePermission, ExecPermission)

	// ========== 7. 未使用变量会编译失败【易错】==========
	// 【对比前端】JS 可以声明不用；Go 本地变量声明后必须使用（_ 可显式丢弃）
	unused := 42
	_ = unused // 用空白标识符忽略

	fmt.Println("02 | 变量与常量完成, globalCount=", globalCount)
}
