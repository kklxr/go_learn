# Go 基础语法课程（面向前端工程师）

面向有编程基础的前端同学：用 **可运行 `.go` 文件 + 规范注释** 建立 Go 语法底座。  
注释即教材，扫读即可复习；关键点标了 `【关键】` / `【易错】` / `【对比前端】`。

## 学习路径

建议按序号 **01 → 11** 顺序学习。每课可独立运行：

```bash
cd 1.base
go run 01_hello_package.go
```

| 节奏 | 建议 |
|------|------|
| 首次学习 | 每课边跑边改，重点盯 `【关键】`/`【易错】` |
| 二次复习 | 只扫文件头「要点」+ `【关键】` 区块，约 30–45 分钟可过一遍 |
| 动手巩固 | 合上注释，默写：切片共享、指针接收者、`errors.Is`、接口方法集 |

> **注意**：本目录有多个 `func main`，请用 `go run 0x_xxx.go` 单文件运行，不要用 `go run .`。

## 文件索引

| 文件 | 主题 | 一句话 |
|------|------|--------|
| [01_hello_package.go](./01_hello_package.go) | 包与入口 | `package main` + 首字母大小写控制导出 |
| [02_variables_constants.go](./02_variables_constants.go) | 变量常量 | `:=`、零值、`iota` |
| [03_basic_types.go](./03_basic_types.go) | 基础类型 | 无隐式转换；`byte`/`rune`/`string` |
| [04_array_slice.go](./04_array_slice.go) | 数组与切片 | `len`/`cap`/`append`、共享底层 |
| [05_map.go](./05_map.go) | map | 读二值、`delete`、遍历无序 |
| [06_control_flow.go](./06_control_flow.go) | 控制流 | 只有 `for`；`switch` 默认不穿透 |
| [07_functions.go](./07_functions.go) | 函数 | 多返回值、闭包、`defer` 栈 |
| [08_struct_method.go](./08_struct_method.go) | 结构体方法 | 无 class；值/指针接收者 |
| [09_interface.go](./09_interface.go) | 接口 | 隐式实现、鸭子类型、类型断言 |
| [10_error_handling.go](./10_error_handling.go) | 错误处理 | 返回 `error`；`Is`/`As`/`%w` |
| [11_go_mod_notes.go](./11_go_mod_notes.go) | go mod | 对应 npm；`go.mod`/`go.sum` |
| [go.mod](./go.mod) | 模块定义 | `module go_learn/base` |

## 与前端心智模型速查

| Go | 前端类比 | 务必记住 |
|----|----------|----------|
| 零值 | 不是 `undefined` | 声明即有零值：`0`/`""`/`false`/`nil` |
| 首字母大写导出 | `export` | 无 `public`/`private` 关键字 |
| 切片 | 可变数组 + 引用视图 | `append` 要接返回值；子切片可能共享底层 |
| map | `Map` / 对象 | 读用 `v, ok := m[k]`；遍历无序 |
| struct+method | class 字段+方法 | 组合（嵌入）优于继承 |
| interface | 结构化类型 / 鸭子类型 | 隐式实现；盯方法集（值 vs 指针） |
| `error` | `Result` 显式传递 | 无 try/catch；可预期失败不要用 panic |
| `go.mod` | `package.json` | `go.sum` ≈ lockfile |

## 常用命令

```bash
go run 04_array_slice.go   # 运行单课
go fmt ./...               # 格式化（强烈养成习惯）
go mod init go_learn/base  # 初始化模块（本目录已完成）
go get <path>@<ver>        # 添加依赖
go mod tidy                # 按源码整理依赖
go doc fmt.Println         # 查文档
go env GOMODCACHE GOPROXY  # 看缓存与代理
```

## 复习清单

二次回顾时自检，不会的回对应文件：

- [ ] 导出规则：大写导出、小写包内
- [ ] `var` / `:=` 区别；短声明「至少一个新变量」
- [ ] 零值表；`iota` 用法
- [ ] 为何 `int` 与 `int64` 不能直接相加
- [ ] `len(string)` 是字节数；`range string` 得到 `rune`
- [ ] 数组是值类型；切片是描述符（ptr+len+cap）
- [ ] `append` 可能换底层数组；`copy` 做独立拷贝
- [ ] map 读二值；不能对 map 元素取地址
- [ ] `if` 初始化语句作用域；`switch` 不用 break
- [ ] `for` 三种形态；`range` 的 value 是拷贝
- [ ] 多返回值；`defer` LIFO；闭包捕获变量
- [ ] 值接收者 vs 指针接收者；嵌入提升
- [ ] 接口隐式实现；`any`；类型断言二值形式
- [ ] 接口含 nil 指针时 `== nil` 为 false 的坑
- [ ] `errors.Is` / `errors.As` / `fmt.Errorf("%w")`
- [ ] panic 仅极端情况；日常返回 error
- [ ] module vs package；为何本目录不能 `go run .`

## 下一步（本阶段刻意不做）

并发：`goroutine` / `channel` / `select` / `context` —— 建议语法课过完后再开专题。
