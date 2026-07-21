// ============================================================
// 05 | Map（键值映射）
// 前端类比：Map / 普通对象；key 必须可比较；遍历无序
// 要点：make/字面量、读二值、delete、遍历无序、不可对元素取地址
// 运行：go run 05_map.go
// ============================================================

package main

import "fmt"

func main() {
	// ========== 1. 创建 map ==========
	// 【关键】var m map[string]int 得到的是 nil map：可读、不可写
	var nilMap map[string]int
	fmt.Println("nilMap == nil?", nilMap == nil, "读不存在的键:", nilMap["a"]) // 0
	// nilMap["a"] = 1 // panic：assignment to entry in nil map

	ages := make(map[string]int) // 可写的空 map
	ages["tom"] = 18
	ages["jerry"] = 20

	scores := map[string]int{ // 字面量
		"math":    90,
		"english": 85,
		"chinese": 95,
	}
	fmt.Println("ages=", ages, "scores=", scores)

	// ========== 2. 读取：二值形式【关键】==========
	// 【对比前端】obj.key 可能 undefined；Go 读不到时返回值类型零值
	// 因此必须用 ok 区分「值为 0」和「键不存在」
	v, ok := ages["tom"]
	fmt.Println("tom:", v, "exists:", ok)

	v2, ok2 := ages["nobody"]
	fmt.Println("nobody:", v2, "exists:", ok2) // 0, false

	// ========== 3. 删除 ==========
	delete(ages, "jerry")
	delete(ages, "nobody") // 删除不存在的键是安全的 no-op
	fmt.Println("after delete:", ages)

	// ========== 4. 遍历：每次顺序不保证【易错】==========
	// 【对比前端】普通对象键序有规则；Go map 故意随机化顺序，防止依赖顺序
	fmt.Println("range map:")
	for k, v := range scores {
		fmt.Println(" ", k, v)
	}

	// 只要 key
	for k := range scores {
		_ = k
	}

	// ========== 5. key 的约束 ==========
	// key 必须可比较（comparable）：不能是 slice/map/function
	// struct 作 key 可以，但字段都必须可比较
	pointCount := map[[2]int]int{
		{1, 2}: 1,
		{3, 4}: 2,
	}
	fmt.Println("array key map:", pointCount)

	// ========== 6. 不可对 map 元素取地址【易错】==========
	// p := &scores["math"] // 编译错误：cannot take address of map element
	// 原因：map 扩容可能搬迁，地址不稳定
	math := scores["math"]
	math++
	scores["math"] = math // 要改就读-改-写
	fmt.Println("updated math:", scores["math"])

	// ========== 7. map 是引用语义 ==========
	// 【对比前端】像对象引用；赋值后共享同一底层哈希表
	ref := scores
	ref["math"] = 100
	fmt.Println("共享:", scores["math"]) // 100

	// 长度
	fmt.Println("len(scores)=", len(scores))

	fmt.Println("05 | map 完成")
}
