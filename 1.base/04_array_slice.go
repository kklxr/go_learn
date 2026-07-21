// ============================================================
// 04 | 数组与切片（Array / Slice）—— Go 最重要的基础之一
// 前端类比：定长数组 vs 可变 Array；切片共享底层，像对象引用易踩坑
// 要点：数组定长；切片 len/cap/append/make；切片表达式；共享底层【易错】
// 运行：go run 04_array_slice.go
// ============================================================

package main

import "fmt"

func main() {
	// ========== 1. 数组：长度是类型的一部分 ==========
	// 【关键】[3]int 与 [4]int 是不同类型；数组是值类型（赋值会拷贝）
	var arr [3]int = [3]int{1, 2, 3}
	arr2 := [...]int{10, 20, 30} // 由字面量推断长度 → [3]int
	fmt.Println("array:", arr, arr2, "len=", len(arr))

	copied := arr // 拷贝整个数组
	copied[0] = 99
	fmt.Println("原数组不受影响:", arr, "copied:", copied)

	// ========== 2. 切片：对底层数组的描述符 ==========
	// 切片结构可理解为：ptr（指向底层数组）+ len + cap
	// len:数组里「已经放了几个东西」 cap:数组里「总共可以放几个东西」
	// 【对比前端】更像「带长度的视图」，不是简单动态数组对象本身
	var s []int             // nil 切片，len=0 cap=0
	s2 := []int{1, 2, 3}    // 字面量创建（同时分配底层数组）
	s3 := make([]int, 3)    // len=3 cap=3，元素为零值
	s4 := make([]int, 2, 5) // len=2 cap=5
	fmt.Println("nil?", s == nil, "s2=", s2)
	fmt.Printf("s3 len=%d cap=%d val=%v\n", len(s3), cap(s3), s3)
	fmt.Printf("s4 len=%d cap=%d val=%v\n", len(s4), cap(s4), s4)

	// ========== 3. append【关键】==========
	// append 可能返回「新切片」（扩容时换底层数组）
	// 【易错】必须接住返回值：s = append(s, x)
	s = append(s, 1)
	s = append(s, 2, 3)
	s = append(s, s2...) // 展开另一个切片追加
	fmt.Println("after append:", s, "len/cap=", len(s), cap(s))

	// ========== 4. 切片表达式 s[low:high] ==========
	// 区间左闭右开；新切片与原切片可能共享底层数组
	base := []int{0, 1, 2, 3, 4, 5}
	sub := base[1:4] // {1,2,3}，len=3；cap 到原数组末尾
	fmt.Printf("sub=%v len=%d cap=%d\n", sub, len(sub), cap(sub))

	// ========== 5. 共享底层 —— 最常见坑【易错】==========
	// 【对比前端】类似两个变量引用同一对象，改属性会互相影响
	a := []int{1, 2, 3, 4}
	b := a[0:2] // {1,2}
	b[0] = 100  // 修改底层 → a 也变
	fmt.Println("共享底层: a=", a, "b=", b)

	// 若要独立拷贝，用 copy
	c := make([]int, len(a))
	copy(c, a) // 返回实际拷贝的元素个数
	c[0] = 999
	fmt.Println("copy 后独立: a=", a, "c=", c)

	// ========== 6. 扩容后不再共享（理解 cap）==========
	x := make([]int, 2, 2) // len=2 cap=2，再 append 必扩容
	x[0], x[1] = 1, 2
	y := x
	x = append(x, 3) // 扩容 → x 指向新底层；y 仍指向旧底层
	x[0] = 77
	fmt.Println("扩容后: x=", x, "y=", y) // y[0] 仍是 1

	// ========== 7. 切片传参是「描述符拷贝」==========
	// 函数内改元素会影响底层；但重新赋值切片头不影响调用方变量本身
	modify(s2)
	fmt.Println("modify 后 s2=", s2)

	// ========== 8. 多维：切片的切片 ==========
	matrix := [][]int{
		{1, 2},
		{3, 4, 5}, // 每行长度可以不同（不像二维数组要求整齐）
	}
	fmt.Println("matrix:", matrix)

	fmt.Println("04 | 数组与切片完成")
}

// modify 修改切片元素会反映到底层数组
func modify(s []int) {
	if len(s) > 0 {
		s[0] = -1
	}
	// s = append(s, 99) // 只改本地切片头，调用方看不到扩容结果
}
