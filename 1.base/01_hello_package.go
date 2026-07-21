// ============================================================
// 01 | 包与入口（package / import / 可见性）
// 前端类比：ES Module 的 export；文件名 ≠ 模块名，包名才是模块边界
// 要点：package main / func main / 首字母大小写控制导出 / import 写法
// 运行：go run 01_hello_package.go
// ============================================================

package main

// 【关键】同一个目录下的 .go 文件必须属于同一个 package。
// 可执行程序的入口包名必须是 main，且必须有 func main()。

import (
	// 标准库导入：路径是「导入路径」，不是「包名」本身
	// 【对比前端】类似 import fs from 'node:fs'，路径由工具解析
	"fmt"
)

// Hello 首字母大写 → 对其他包可见（导出）
// 【对比前端】相当于 export function Hello()
// 【关键】Go 没有 public/private 关键字，只用首字母大小写控制可见性
func Hello(name string) string {
	return "Hello, " + name
}

// greet 首字母小写 → 仅本包内可见（未导出）
// 【对比前端】相当于不 export 的模块内部函数
func greet(name string) string {
	return "hi, " + name
}

func main() {
	// ========== 1. 程序入口 ==========
	// 【关键】go run / go build 找的是 package main 里的 func main()
	// main 不能有参数，也不能有返回值（退出码用 os.Exit）
	fmt.Println(Hello("Go"))
	fmt.Println(greet("frontend"))

	// ========== 2. 包的心智模型 ==========
	// 【对比前端】
	//   JS:  一个文件 ≈ 一个模块，用 export/import 控制边界
	//   Go:  一个目录 ≈ 一个包，包内符号直接互用，跨包靠「导出」
	// 【易错】文件名叫 utils.go 不代表包名是 utils；包名写在 package 行

	// ========== 3. import 常见写法（本文件用标准写法） ==========
	// import "fmt"                    // 默认：包名通常是路径最后一段
	// import f "fmt"                  // 别名导入（避免重名）
	// import . "fmt"                  // 点导入：直接用 Println（一般不推荐）
	// import _ "net/http/pprof"       // 空白导入：只执行 init，不使用符号
	//                                 // 【对比前端】类似副作用 import './polyfill'

	fmt.Println("01 | package 入门完成")
}
