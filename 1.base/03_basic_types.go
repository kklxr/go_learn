// ============================================================
// 03 | 基础数据类型与类型转换
// 前端类比：TS 类型更「窄」；Go 数值类型之间没有隐式转换
// 要点：int/int64/float64/bool/string/byte/rune；显式转换；字符串与字节
// 运行：go run 03_basic_types.go
// ============================================================

package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	// ========== 1. 数值类型 ==========
	// 【关键】int 大小依赖平台（32/64 位）；需要固定宽度时用 int32/int64 等
	var i int = 42
	var i64 int64 = 42
	var f64 float64 = 3.14
	// var b bool = true
	b := true

	fmt.Println("int/int64/float64/bool:", i, i64, f64, b)

	// ========== 2. 没有隐式数值转换【易错】==========
	// 【对比前端】JS 里 1 + 1.5 会自动；Go 不同类型不能直接运算
	// var sum = i + i64 // 编译错误：int 与 int64
	sum := int64(i) + i64 // 必须显式转换
	fmt.Println("显式转换求和:", sum)

	// float 与 int 也要显式转换
	ratio := float64(i) / 10
	fmt.Println("ratio:", ratio)

	// ========== 3. string / byte / rune【关键】==========
	// string : 不可变的字节序列（UTF-8 文本常见载体）
	// byte   : uint8 的别名，表示一个字节
	// rune   : int32 的别名，表示一个 Unicode 码点（大致对应「一个字符」）
	//
	// 【对比前端】
	//   JS string 按 UTF-16 code unit；"😀".length === 2
	//   Go 用 range 字符串按 rune；len(s) 是字节长度

	s := "Go语言😀"
	fmt.Println("len(字节数) =", len(s))                     // 字节长度
	fmt.Println("RuneCount =", utf8.RuneCountInString(s)) // 字符（码点）数

	// 按字节遍历
	fmt.Print("bytes: ")
	for i := 0; i < len(s); i++ {
		fmt.Printf("%x ", s[i]) // s[i] 类型是 byte
	}
	fmt.Println()

	// 按 rune 遍历（推荐处理中文/emoji）
	fmt.Print("runes: ")
	for _, r := range s {
		fmt.Printf("%c(%U) ", r, r) // r 类型是 rune
	}
	fmt.Println()

	// ========== 4. 字符串与 []byte / []rune 互转 ==========
	bs := []byte("abc") // 复制为字节切片
	rs := []rune("语言")  // 复制为码点切片
	s2 := string(bs)
	s3 := string(rs)
	fmt.Println("互转:", s2, s3, string(bs[0])) // string(65) 是 "A"，不是 "65"

	// 【易错】数字转字符串不要用 string(数字期望值)，要用 strconv
	// string(65) == "A"；要 "65" 请用 strconv.Itoa(65)

	// ========== 5. 类型定义 vs 类型别名 ==========
	// type MyInt int     → 新类型，与 int 不能直接混用，需显式转换
	// type MyInt = int   → 别名，完全等同 int
	type UserID int
	var uid UserID = 1001
	var n int = int(uid) // 必须转换
	fmt.Println("UserID:", uid, "as int:", n)

	// ========== 6. 零值再强调 ==========
	var empty string
	fmt.Printf("空字符串零值: %q, 是否等于空: %v\n", empty, empty == "")

	fmt.Println("03 | 基础类型完成")
}
