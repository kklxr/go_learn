# Go 第二阶段：并发 · HTTP · 核心标准库

衔接 [`../1.base`](../1.base)：语法底座已有，本阶段补上 **与前端差异最大、后端最核心** 的能力——真并发、请求生命周期（context）、以及标准库 HTTP/JSON/IO。

> 大白话：前端是一个服务员同时记多桌（单线程异步）；Go 是直接雇很多轻量服务员同时干活（goroutine），再用 channel/context 把活协调好、按时收工。

## 本阶段目标

学完应能：

1. 用 goroutine + channel + select 协调并发，并会用 WaitGroup/Mutex 收尾与护数据  
2. 在调用链上传递 context，做取消与超时，避免请求堆积  
3. 用标准库写出可退出的 HTTP Server，并用带超时的 Client 调下游  
4. 处理 JSON / 文件 IO，拼出「一个接口里并发调几个依赖再聚合」的雏形（见 11）

## 学习路径

按 **01 → 11** 顺序。每课可独立运行：

```bash
cd 2.backend
go run 01_goroutine.go
```

| 节奏 | 建议 |
|------|------|
| 首次学习 | 边跑边改；文件头「学习目标」先自检，再盯正文 `【关键】`/`【易错】` |
| 二次复习 | 只扫各文件头 + README 勾选清单，约 40–60 分钟 |
| 动手巩固 | 默写：worker pool、`NewRequestWithContext`、select 超时、ctx 向下传 |

> **注意**：本目录有多个 `func main`，请用 `go run 0x_xxx.go`，不要用 `go run .`。

## 文件索引

| 文件 | 主题 | 学习目标（一句话） |
|------|------|-------------------|
| [01_goroutine.go](./01_goroutine.go) | goroutine | 会启动协程，并理解 main 退出即进程退出 |
| [02_channel.go](./02_channel.go) | channel | 会收发/关闭/range，分清有无缓冲 |
| [03_select.go](./03_select.go) | select | 会多路等待、超时、非阻塞 default |
| [04_sync.go](./04_sync.go) | sync | 会 WaitGroup/Mutex；知道何时用锁 |
| [05_context.go](./05_context.go) | context | 会取消/超时并向下传递（后端精髓） |
| [06_time.go](./06_time.go) | time | 会 Timer/Ticker，并能进 select |
| [07_json.go](./07_json.go) | JSON | 会 Marshal/Unmarshal 与 tag |
| [08_io_os.go](./08_io_os.go) | io/os | 懂 Reader/Writer，会读写文件 |
| [09_http_server.go](./09_http_server.go) | HTTP Server | 会 Handler、中间件雏形、优雅退出 |
| [10_http_client.go](./10_http_client.go) | HTTP Client | 会带 Timeout/context 的下游调用 |
| [11_patterns.go](./11_patterns.go) | 并发模式 | 会 worker pool、fan-in、防泄漏 |
| [go.mod](./go.mod) | 模块 | `module go_learn/backend` |

## 与前端心智速查

| Go | 前端类比 | 务必记住 |
|----|----------|----------|
| goroutine | Promise / 后台任务 | 真并行、成本极低；main 退出会掐掉其它协程 |
| channel | 类型化消息管道 | 阻塞语义；发送方 close；勿重复 close |
| select | Promise.race | 多 case 同时就绪则随机选 |
| WaitGroup | Promise.all | Add 在 go 前；Done 用 defer |
| Mutex | （少见） | 共享内存才锁；优先通信 |
| context | AbortController + 超时 | 调用链第一个参数传 ctx |
| http.Server | Express 最小形态 | `r.Context()` 随请求取消 |
| http.Client | fetch / axios | 设超时；关闭 Body |
| encoding/json | stringify/parse | Unmarshal 要指针；数字进 any 是 float64 |

## 常用命令

```bash
go run 05_context.go
go fmt ./...
go test -race ./...   # 有测试时用来抓 data race（心智：并发课必知）
go doc context
go doc net/http
```

## 复习清单

- [ ] `go f()` 后主流程继续；等待用 channel / WaitGroup，别依赖乱 Sleep（演示除外）
- [ ] 无缓冲 = 同步会面；有缓冲 = 队列
- [ ] close 后 range 结束；向已关闭 channel 发送会 panic
- [ ] select + `time.After` / `ctx.Done()` / `default`
- [ ] WaitGroup：Add → go → defer Done → Wait
- [ ] Mutex 保护共享计数/map；能 channel 就别抢锁
- [ ] context：WithTimeout、向下传、defer cancel
- [ ] WithValue 只放 trace 类元数据
- [ ] JSON tag、`json:"-"`、Unmarshal 指针
- [ ] Reader/Writer；`defer f.Close()`
- [ ] HandleFunc / 中间件包装；Server 设超时；Shutdown
- [ ] `NewRequestWithContext`；读完并 Close Body
- [ ] worker pool 控制并发度；每个 goroutine 都有退出条件

## 刻意不做（已开第三阶段）

- Gin/Echo 等 Web 框架 → 见 [`../3.gin`](../3.gin)  
- 数据库 / ORM → 见 [`../3.gorm`](../3.gorm)  
- TCP/UDP 手写、gRPC、微服务治理  
- GMP 调度器源码深挖  

## 下一步

第三阶段：[Gin 框架核心](../3.gin)——路由、中间件、绑定校验、统一响应、路由分组。

GORM：[从零到常用](../3.gorm)——学完 Gin 后、进 [`../4.project`](../4.project) 前。

## 与第一阶段文件头的差异

本阶段每课开头在「主题 / 类比 / 要点 / 运行」之上，增加了 **学习目标**、**要点多行展开**、**企业用途**，方便二次扫读时先对齐「学完能干什么」。
