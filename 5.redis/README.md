# Go 第五阶段补充：Redis 从零到常用

衔接 [`../4.1JWT`](../4.1JWT) → **本目录** → 以后的 [`../4.project`](../4.project) 第五阶段。JWT 把「无状态票据」跑通了；Redis 补上缓存、限流、黑名单这些**带 TTL 的服务端状态**。本课**不改** 4.1JWT / 4.project 代码。

> 内容对齐 [Redis 官方文档](https://redis.io/docs/latest/) 的数据类型与常见模式，版本锁定 **Redis 8（Docker `redis:8-alpine`）/ go-redis v9 / Go 1.25+**。主 API 用 `github.com/redis/go-redis/v9`（每个命令带 `context`）。

每一课文件头固定：**本节 → 学什么 → 语法 → 掌握 → 关键点 → 对照官网**。正文标 `【关键】` / `【易错】`；文末给运行命令、预期输出、小练习。二次复习只扫文件头 + 本 README + [语法速查.md](./语法速查.md)。

## 阅读与运行

本课需要 **Docker 起真实 Redis**（没有像 GORM 课那样的纯内存替代）。未启动时各课打印说明并退出，不 panic。

```bash
cd 5.redis
docker compose up -d
go mod download
go run "01_入门/02_安装与连接.go"
```

对照命令（另开终端）：

```bash
docker exec -it golearn-redis redis-cli
GET golearn:intro:hello
```

> **注意**：同一章节目录里有多个 `func main`，不要 `go run .`。目录名含中文，不要在本模块根执行 `go mod tidy`（Go 会把中文路径当成非法 import）；依赖已写入 `go.mod`，用 `go run "目录/文件.go"` 即可。

未启动 Redis 时该课会打印说明并退出，不 panic。

| 节奏 | 建议 |
|------|------|
| 首次学习 | 按 01→06 顺序，边跑 Go 边用 redis-cli 对照 |
| 二次复习 | 扫各文件头「语法」+ [语法速查.md](./语法速查.md)，约 40 分钟 |
| 动手巩固 | 合上注释默写：`redis.Nil`、`SET` 清 TTL、Cache-Aside、锁的 token+Lua、黑名单 TTL |

## 文件索引

### 1. 入门

| 文件 | 主题 | 一句话 | 关键 API |
|------|------|--------|----------|
| [01_入门/01_Redis是什么.go](./01_入门/01_Redis是什么.go) | 心智 | 内存数据结构服务器，不是更快的 MySQL | 与 MySQL 分工 |
| [01_入门/02_安装与连接.go](./01_入门/02_安装与连接.go) | 连接 | NewClient + Ping | `redis.NewClient`、`Ping` |
| [01_入门/03_Key与TTL.go](./01_入门/03_Key与TTL.go) | Key | 命名、EXISTS、过期 | `TTL`、`EXPIRE`、`DEL` |

### 2. String

| 文件 | 主题 | 一句话 | 关键 API |
|------|------|--------|----------|
| [02_String/01_GET_SET.go](./02_String/01_GET_SET.go) | 读写 | 缺 key 是 Nil 不是空串 | `Get`、`Set`、`SetNX`、`MGet` |
| [02_String/02_过期.go](./02_String/02_过期.go) | TTL | SET 不带过期会清掉旧 TTL | `SetArgs{KeepTTL}`、`GetEx` |
| [02_String/03_INCR与SETNX.go](./02_String/03_INCR与SETNX.go) | 原子 | 计数与占坑 | `Incr`、`SetNX` |

### 3. 数据结构

| 文件 | 主题 | 一句话 | 关键 API |
|------|------|--------|----------|
| [03_数据结构/01_Hash.go](./03_数据结构/01_Hash.go) | Hash | 改一个字段不必整包 JSON | `HSet`、`HGet`、`HGetAll` |
| [03_数据结构/02_List.go](./03_数据结构/02_List.go) | List | 队列与最新 N 条 | `LPush`、`RPop`、`LTrim`、`BLPop` |
| [03_数据结构/03_Set.go](./03_数据结构/03_Set.go) | Set | 去重、是否成员、交集 | `SAdd`、`SIsMember`、`SInter` |
| [03_数据结构/04_ZSet.go](./03_数据结构/04_ZSet.go) | ZSet | 排行榜与延时任务 | `ZAdd`、`ZRevRange`、`ZRangeByScore` |
| [03_数据结构/05_怎么选型.go](./03_数据结构/05_怎么选型.go) | 选型 | 先问需求再选结构 | 决策捷径 |

### 4. 客户端

| 文件 | 主题 | 一句话 | 关键 API |
|------|------|--------|----------|
| [04_客户端/01_Client与连接池.go](./04_客户端/01_Client与连接池.go) | 池 | 进程级一个 Client | `Options`、`PoolStats` |
| [04_客户端/02_Pipeline.go](./04_客户端/02_Pipeline.go) | 打包 | 降 RTT；MULTI 无回滚 | `Pipeline`、`TxPipeline` |
| [04_客户端/03_错误处理.go](./04_客户端/03_错误处理.go) | 错误 | Nil / 超时 / WRONGTYPE | `errors.Is(err, redis.Nil)` |
| [04_客户端/04_Scan.go](./04_客户端/04_Scan.go) | 遍历 | 生产禁用 KEYS | `Scan` |

### 5. 后端场景（孤立 demo，不引用 4.1JWT）

| 文件 | 主题 | 一句话 | 关键 API |
|------|------|--------|----------|
| [05_后端场景/01_CacheAside.go](./05_后端场景/01_CacheAside.go) | 旁路缓存 | miss 回源，写 DB 后删缓存 | `Get` + `Set` + `Del` |
| [05_后端场景/02_穿透击穿雪崩.go](./05_后端场景/02_穿透击穿雪崩.go) | 三大问题 | 空值 / SETNX 单飞 / TTL 抖动 | 短 TTL 空串 |
| [05_后端场景/03_分布式锁.go](./05_后端场景/03_分布式锁.go) | 锁 | NX+EX + Lua 对 token 再删 | `SetNX`、`Eval` |
| [05_后端场景/04_限流.go](./05_后端场景/04_限流.go) | 限流 | 固定窗口 INCR；滑动 ZSet | `Incr`+`Expire` |
| [05_后端场景/05_Token黑名单.go](./05_后端场景/05_Token黑名单.go) | 吊销 | jti + TTL=剩余寿命 | 对照 4.1JWT 第 6 课 |

### 6. 运维概念

| 文件 | 主题 | 一句话 | 关键 API |
|------|------|--------|----------|
| [06_运维概念/01_RDB与AOF.go](./06_运维概念/01_RDB与AOF.go) | 持久化 | 本课 compose 重启即空库 | `INFO persistence` |
| [06_运维概念/02_内存与淘汰.go](./06_运维概念/02_内存与淘汰.go) | 内存 | 必须设上限和 TTL | `maxmemory-policy` |
| [06_运维概念/03_单机就够了.go](./06_运维概念/03_单机就够了.go) | 拓扑 | 哨兵/集群以后再说 | `ROLE` |
| [06_运维概念/04_什么时候不用Redis.go](./06_运维概念/04_什么时候不用Redis.go) | 边界 | 权威数据留 MySQL | SCAN 反例 |

## 与前后阶段对照

| 已学 / 将学 | 本课 |
|-------------|------|
| MySQL + GORM | Redis 是副本或临时状态，不是第二套 ORM |
| `2.backend` context | 每个 Redis 命令的第一个参数 |
| `3.gin` Redis 会话 | 学完 Hash 后对照 [`02_基于Redis的会话.go`](../3.gin/中间件/11_会话管理/02_基于Redis的会话.go) |
| `4.1JWT` 无状态 JWT | [`05_Token黑名单.go`](./05_后端场景/05_Token黑名单.go) 解释坑，不改那份代码 |
| 以后 4.project 第五阶段 | 文章缓存、登录限流、Refresh jti 黑名单 |

## 复习清单

- [ ] 能说出 Redis 与 MySQL 各自适合什么
- [ ] 会 `NewClient` + `Ping`；知道命令都要 `ctx`
- [ ] 缺 key 用 `errors.Is(err, redis.Nil)`，不和空字符串、超时炖一锅
- [ ] Key 用冒号分层；缓存必带 TTL
- [ ] `SET` 不带过期会清掉旧 TTL；KeepTTL / 每次带 EX
- [ ] `INCR` 原子；限流只在 count==1 时 `EXPIRE`
- [ ] Hash 改字段；List 队列；Set 去重；ZSet 排行/延时
- [ ] 进程级一个 Client，不要每个请求 New
- [ ] Pipeline 降 RTT；MULTI/EXEC 无回滚；条件原子用 Lua
- [ ] 生产禁用 `KEYS`，用 `SCAN`
- [ ] Cache-Aside：读 miss 回源，写 DB 后删缓存
- [ ] 穿透缓存空值、击穿单飞、雪崩 TTL 抖动
- [ ] 锁：SET NX EX + token + Lua 删
- [ ] 黑名单：jti，TTL=Token 剩余寿命
- [ ] 本课环境重启丢数据；黑名单依赖 Redis 在线

## 刻意不做

Cluster / Sentinel、Redis Streams、JSON/Bloom/Vector（Redis 8 有）、Redlock 多节点、客户端缓存（go-redis v9.22 实验特性）、把 Redis 焊进 4.1JWT。需要时直接查 [Redis 文档](https://redis.io/docs/latest/)。

## 下一步

学完复习清单后，再进 [`4.project`](../4.project) 第五阶段：把本课 05 章三招接到文章缓存、登录限流、Refresh 黑名单。现在不要改 JWT 项目。
