// ============================================================
// 09 | 接口（interface）—— Go 的灵魂之一
// 前端类比：鸭子类型 / TS structural typing；满足方法集合即实现，无需 implements
// 要点：隐式实现、小接口、any、类型断言、类型 switch、方法集
// 运行：go run 09_interface.go
// ============================================================

package main

import (
	"fmt"
	"io"
	"strings"
)

// ========== 1. 定义接口 ==========
// 【关键】接口只定义「行为」；谁实现了这些方法，谁就是该接口类型
// 【对比前端】像 duck typing：If it walks like a duck...
// Go 没有显式 implements（可写 var _ Interface = (*T)(nil) 做编译期检查）

type Speaker interface {
	Speak() string
}

type Mover interface {
	Move(distance int) string
}

// 接口组合：嵌入其他接口
type Animal interface {
	Speaker
	Mover
}

// ========== 2. 隐式实现 ==========
type Dog struct {
	Name string
}

func (d Dog) Speak() string {
	return d.Name + ": woof"
}

func (d Dog) Move(distance int) string {
	return fmt.Sprintf("%s runs %dm", d.Name, distance)
}

type Robot struct {
	Model string
}

func (r Robot) Speak() string {
	return r.Model + ": beep"
}

func (r *Robot) Move(distance int) string { // 指针接收者
	return fmt.Sprintf("%s rolls %dm", r.Model, distance)
}

// 编译期断言：确保 Dog 实现了 Animal（不满足则编译失败）
var _ Animal = Dog{}
var _ Animal = (*Robot)(nil) // Robot 的 Move 是指针接收者 → 只有 *Robot 实现 Animal

func saySomething(s Speaker) {
	fmt.Println(s.Speak())
}

func main() {
	// ========== 3. 接口变量持有「(动态类型, 动态值)」==========
	// var s Speaker
	var s Dog

	s = Dog{Name: "Buddy"}
	saySomething(s)

	r := &Robot{Model: "R2"}
	saySomething(r)

	var a Animal = Dog{Name: "Rex"}
	fmt.Println(a.Speak(), "|", a.Move(10))

	// ========== 4. 方法集【易错】【关键】==========
	// T 的方法集：所有值接收者方法
	// *T 的方法集：值接收者 + 指针接收者方法
	//
	// 因此：Robot 的 Move 是指针接收者 →
	//   var x Animal = Robot{}   // 编译错误
	//   var x Animal = &Robot{}  // OK
	//
	// 【对比前端】class 方法总在实例上；Go 要额外记方法集规则

	// ========== 5. 空接口 / any ==========
	// interface{} 与 any 等价（Go 1.18+）：可承接任意类型
	var anyVal any = 42
	anyVal = "hello"
	anyVal = Dog{Name: "AnyDog"}
	fmt.Printf("any value: %#v\n", anyVal)

	// ========== 6. 类型断言 ==========
	// 【对比前端】有点像判断 instanceof / 收窄类型，但语法不同
	var sp Speaker = Dog{Name: "Assert"}
	d, ok := sp.(Dog) // 二值形式：失败不 panic
	fmt.Println("assert Dog:", d, ok)

	_, ok2 := sp.(*Dog)
	fmt.Println("assert *Dog:", ok2)

	// 单值断言失败会 panic：dog := sp.(Dog) 在类型不对时炸
	// 生产代码优先用二值形式

	// ========== 7. 类型 switch ==========
	printType(42)
	printType("hi")
	printType(Dog{Name: "Sw"})
	printType(3.14)

	// ========== 8. 小接口哲学 ==========
	// 【关键】Go 标准库偏好小接口，例如 io.Reader 只有一个 Read 方法
	// 组合小接口 > 造大而全接口
	var reader io.Reader = strings.NewReader("hello interface")
	buf := make([]byte, 5)
	n, _ := reader.Read(buf)
	fmt.Println("io.Reader read:", string(buf[:n]))

	// ========== 9. 接口与 nil【易错】==========
	// 接口值 == nil 当且仅当「类型和值都为 nil」
	var dogPtr *Dog = nil
	var sp2 Speaker = dogPtr                // 动态类型是 *Dog，动态值是 nil → 接口本身 ≠ nil
	fmt.Println("sp2 == nil ?", sp2 == nil) // false！经典坑
	if sp2 != nil {
		// 调用会因为内部 nil 指针而可能 panic，取决于方法实现
		// 这里 Speak 是值接收者，调用前会解引用？实际上 (nil *Dog).Speak 会 panic
		// 演示：用安全判断
		fmt.Println("接口非 nil，但内部动态值可能是 nil —— 务必注意")
	}

	fmt.Println("09 | 接口完成")
}

func printType(v any) {
	switch t := v.(type) {
	case int:
		fmt.Println("type switch int:", t)
	case string:
		fmt.Println("type switch string:", t)
	case Dog:
		fmt.Println("type switch Dog:", t.Name)
	default:
		fmt.Printf("type switch other: %T\n", t)
	}
}
