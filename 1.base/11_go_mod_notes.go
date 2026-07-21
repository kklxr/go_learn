// ============================================================
// 11 | 包管理 go mod（对应前端 npm / yarn / pnpm）
// 前端类比：go.mod ≈ package.json；go.sum ≈ lockfile（精确校验）
// 要点：module 路径、init/tidy/get、语义化版本、replace、常用命令
// 运行：go run 11_go_mod_notes.go
// ============================================================

package main

import (
	"fmt"
	"runtime"
)

/*
【对比前端速查】

  npm / yarn / pnpm          Go modules
  ----------------------     ---------------------------------
  package.json               go.mod
  package-lock / yarn.lock   go.sum（内容哈希，防篡改）
  npm install                go mod download / go mod tidy
  npm install lodash         go get github.com/xxx/yyy@v1.2.3
  dependencies               require 块
  node_modules               模块缓存（GOMODCACHE），不进项目目录
  "name" 字段                module 路径（如 go_learn/base）
  npx / scripts              go run / go generate / Makefile 等

本目录已执行：
  go mod init go_learn/base

生成的 go.mod 大致形如：
  module go_learn/base
  go 1.22   // 或你本机工具链版本
*/

func main() {
	// ========== 1. 当前模块与工具链信息 ==========
	fmt.Println("Go version:", runtime.Version())
	fmt.Println("本课模块名（见同目录 go.mod）: go_learn/base")

	// ========== 2. 核心命令（背下来）==========
	// go mod init <modulePath>  初始化模块（只做一次）
	// go get <path>@<version>   添加/升级/降级依赖
	// go mod tidy               按源码引用增删依赖，整理 go.mod/go.sum
	// go mod download           下载依赖到缓存
	// go list -m all            列出当前构建用到的模块
	// go env GOMODCACHE         查看模块缓存目录
	// go env GOPROXY            代理（国内常用 https://goproxy.cn,direct）

	fmt.Println()
	fmt.Println("常用命令备忘:")
	fmt.Println("  go mod init go_learn/base")
	fmt.Println("  go get golang.org/x/example@latest")
	fmt.Println("  go mod tidy")
	fmt.Println("  go run .   /  go run 01_hello_package.go")

	// ========== 3. 语义化版本【关键】==========
	// Go 依赖默认遵循 semver：
	//   v1.2.3          稳定版本
	//   v0.x.x          不保证稳定
	//   v2+ 模块路径必须带 /v2 后缀（重大破坏性变更约定）
	// 【对比前端】类似 package.json 的 "lodash": "^4.17.21"，
	//   但 Go 用最小版本选择（MVS），不是「尽量新」

	// ========== 4. go.sum 是什么 ==========
	// 记录模块内容的加密哈希；提交到 git，保证团队/CI 拿到同一份依赖
	// 【对比前端】lockfile；不要手动改

	// ========== 5. replace：本地替换（调试/私有库常用）==========
	// 在 go.mod 中可写：
	//   replace github.com/foo/bar => ../bar
	// 【对比前端】像 "resolutions" / link / file:../local-pkg
	// 本课不实际引入第三方，避免干扰学习目录干净

	// ========== 6. 本课程目录的运行方式【易错】==========
	// 本目录有多个 package main + 多个 main()，因此：
	//   ✅ go run 01_hello_package.go     // 单文件运行
	//   ❌ go run .                       // 会因多个 main 冲突失败
	// 等你做成真正项目时，通常一个 main 包只有一个入口

	// ========== 7. 与「包（package）」的关系 ==========
	// module = 版本管理边界（发布/依赖单位）
	// package = 源码编译边界（一个目录一个包名）
	// 【对比前端】monorepo 里一个 package.json ≈ 一个 module；
	//   一个目录的 export ≈ 一个 package

	fmt.Println()
	fmt.Println("11 | go mod 概念课完成（无第三方依赖，目录保持干净）")
}
