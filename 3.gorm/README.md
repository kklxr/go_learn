# Go 第三阶段补充：GORM 从零到常用

衔接 [`../3.gin`](../3.gin) → **本目录** → [`../4.project`](../4.project)。Gin 负责 HTTP，GORM 负责把 Go 结构体映射成表并完成 CRUD；第四章项目把两者拼在一起。

> 内容对齐 [GORM 官方中文文档](https://gorm.io/zh_CN/docs/) 的常用章节，版本锁定 **GORM v1.31.x / Go 1.25+**，与 [`../4.project/go.mod`](../4.project/go.mod) 一致。主 API 用官网「传统 API」（`db.Create` / `db.First`），因为第四章就是这套；泛型 API 见最后一课。

每一课文件头固定：**本节 → 学什么 → 语法 → 掌握 → 关键点 → 对照官网**。正文标 `【关键】` / `【易错】`；文末给运行命令、预期输出、小练习。二次复习只扫文件头 + 本 README + [语法速查.md](./语法速查.md)。

## 阅读与运行

日常课用 **纯 Go SQLite**（`github.com/glebarez/sqlite`，Windows 免 CGO），内存库，终端会打印 SQL。无需 Docker。

```bash
cd 3.gorm
go mod download
go run "01_入门/02_安装与连接.go"
```

> **注意**：同一章节目录里有多个 `func main`，不要 `go run .`。目录名含中文，不要在本模块根执行 `go mod tidy`（Go 会把中文路径当成非法 import）；依赖已写入 `go.mod`，用 `go run "目录/文件.go"` 即可。

MySQL 课（`01_入门/03_连接MySQL.go`）复用第四章的 compose：

```bash
cd ../4.project
docker compose up -d
cd ../3.gorm
go run "01_入门/03_连接MySQL.go"
```

未启动 MySQL 时该课会打印说明并退出，不 panic。

| 节奏 | 建议 |
|------|------|
| 首次学习 | 按 01→06 顺序，边跑边看终端 SQL |
| 二次复习 | 扫各文件头「语法」+ [语法速查.md](./语法速查.md)，约 40 分钟 |
| 动手巩固 | 合上注释默写：零值陷阱、软删、Preload、Transaction |

## 文件索引

### 1. 入门

| 文件 | 主题 | 一句话 | 关键 API |
|------|------|--------|----------|
| [01_入门/01_ORM是什么.go](./01_入门/01_ORM是什么.go) | ORM 心智 | struct 映射成表，CRUD 对应 SQL | Create ≈ INSERT，Find ≈ SELECT |
| [01_入门/02_安装与连接.go](./01_入门/02_安装与连接.go) | 连接 SQLite | Open + Logger 打印 SQL | `gorm.Open`、`logger.Info` |
| [01_入门/03_连接MySQL.go](./01_入门/03_连接MySQL.go) | 连接 MySQL | DSN 与连接池，对照第四章 | `mysql.Open`、`db.DB()` |

### 2. 模型

| 文件 | 主题 | 一句话 | 关键 API |
|------|------|--------|----------|
| [02_模型/01_模型定义与约定.go](./02_模型/01_模型定义与约定.go) | 约定 | 表名复数、列名 snake_case、主键 ID | 零配置即可建表 |
| [02_模型/02_gormModel与软删除.go](./02_模型/02_gormModel与软删除.go) | gorm.Model | 嵌入即带 ID/时间戳/软删 | `gorm.Model`、`DeletedAt` |
| [02_模型/03_字段标签.go](./02_模型/03_字段标签.go) | 标签 | size / not null / uniqueIndex / - | `` `gorm:"..."` `` |
| [02_模型/04_嵌入结构体.go](./02_模型/04_嵌入结构体.go) | 嵌入 | 匿名嵌入 vs embedded 标签 | 对照第四章 `Base` |

### 3. CRUD

| 文件 | 主题 | 一句话 | 关键 API |
|------|------|--------|----------|
| [03_CRUD/01_创建.go](./03_CRUD/01_创建.go) | 创建 | 单条、批量、Select/Omit | `Create` |
| [03_CRUD/02_查询.go](./03_CRUD/02_查询.go) | 查询 | First/Take/Last/Find、主键 | `First`、`Find` |
| [03_CRUD/03_条件查询.go](./03_CRUD/03_条件查询.go) | 条件 | Where/Not/Or；struct 零值陷阱 | `Where`、map vs struct |
| [03_CRUD/04_高级查询.go](./03_CRUD/04_高级查询.go) | 分页聚合 | Model/Order/Limit/Offset/Count | 对照第四章 `List` |
| [03_CRUD/05_更新.go](./03_CRUD/05_更新.go) | 更新 | Updates 跳过零值；map 可写零值 | `Update`/`Updates`/`Save` |
| [03_CRUD/06_删除.go](./03_CRUD/06_删除.go) | 删除 | 软删默认；Unscoped 物理删 | `Delete`、`Unscoped` |

### 4. 关联

| 文件 | 主题 | 一句话 | 关键 API |
|------|------|--------|----------|
| [04_关联/01_BelongsTo与HasMany.go](./04_关联/01_BelongsTo与HasMany.go) | 一对多 | User has many Article | `foreignKey:UserID` |
| [04_关联/02_HasOne与Many2Many.go](./04_关联/02_HasOne与Many2Many.go) | 一对一/多对多 | Profile；article_tags 中间表 | `many2many` |
| [04_关联/03_Preload与Joins.go](./04_关联/03_Preload与Joins.go) | 预加载 | Preload 防 N+1；Joins 筛关联 | `Preload`、`Joins` |
| [04_关联/04_关联模式.go](./04_关联/04_关联模式.go) | Association | 改关系，不一定删记录 | `Append`/`Replace`/`Clear` |

### 5. 进阶常用

| 文件 | 主题 | 一句话 | 关键 API |
|------|------|--------|----------|
| [05_进阶常用/01_事务.go](./05_进阶常用/01_事务.go) | 事务 | 推荐 Transaction(fn) | `db.Transaction` |
| [05_进阶常用/02_钩子.go](./05_进阶常用/02_钩子.go) | 钩子 | CRUD 前后回调 | `BeforeCreate`、`AfterFind` |
| [05_进阶常用/03_Scopes.go](./05_进阶常用/03_Scopes.go) | Scopes | 复用分页/未删除等条件 | `db.Scopes(...)` |
| [05_进阶常用/04_Upsert与FirstOrCreate.go](./05_进阶常用/04_Upsert与FirstOrCreate.go) | Upsert | 有则取、无则建；冲突更新 | `FirstOrCreate`、`OnConflict` |
| [05_进阶常用/05_原生SQL.go](./05_进阶常用/05_原生SQL.go) | 原生 SQL | 复杂查询不必硬用 ORM | `Raw`、`Exec`、`Scan` |
| [05_进阶常用/06_错误处理.go](./05_进阶常用/06_错误处理.go) | 错误 | 记录不存在 vs 真错误 | `ErrRecordNotFound` |
| [05_进阶常用/07_Context与Session.go](./05_进阶常用/07_Context与Session.go) | Session | 取消、DryRun、跳过默认事务 | `WithContext`、`Session` |
| [05_进阶常用/08_迁移.go](./05_进阶常用/08_迁移.go) | 迁移 | AutoMigrate 能做/不能做 | `AutoMigrate` vs SQL 脚本 |

### 6. 对照项目

| 文件 | 主题 | 一句话 | 关键 API |
|------|------|--------|----------|
| [06_对照项目/01_Repository模式.go](./06_对照项目/01_Repository模式.go) | 收束 | 把 API 收成 Repository | 对齐第四章 `UserRepository` |
| [06_对照项目/02_泛型API简介.go](./06_对照项目/02_泛型API简介.go) | 泛型 API | 能读官网即可；第四章仍用传统 API | `gorm.G[T]` |

## 与 4.project 对照

读第四章源码时，按这张表回本课：

| 第四章写法 | 本课 |
|------------|------|
| [`database.go` 连接/连接池/Logger](../4.project/internal/database/database.go) | `01_入门/02`、`01_入门/03` |
| [`model/base.go` 嵌入 Base + 软删](../4.project/internal/model/base.go) | `02_模型/02`、`02_模型/04` |
| `` `gorm:"size:64;not null;uniqueIndex"` `` | `02_模型/03` |
| `db.Create` / `db.First` / `db.Save` / `db.Delete` | `03_CRUD/01`、`02`、`05`、`06` |
| `Model` + `Count` + `Limit` + `Offset` + `Order` | `03_CRUD/04` |
| `TodoFilter` 用 `*bool` 区分「没传」和 `false` | `03_CRUD/03`（零值陷阱） |
| `Has many` / `Belongs to` + `foreignKey` | `04_关联/01` |
| `Preload("User").First` | `04_关联/03` |
| `errors.Is(err, gorm.ErrRecordNotFound)` 转 `nil, nil` | `05_进阶常用/06` |
| `AutoMigrate` + [`migrations/001_init.sql`](../4.project/migrations/001_init.sql) | `05_进阶常用/08` |
| [`repository/user.go`](../4.project/internal/repository/user.go) 整文件 | `06_对照项目/01` |

## 复习清单

- [ ] 能说出 ORM 与手写 SQL 各自适合什么
- [ ] 会 `gorm.Open` + Logger；知道内存 SQLite 要 `SetMaxOpenConns(1)`
- [ ] 会读 DSN；会用 `db.DB()` 设连接池
- [ ] 表名复数、列名 snake_case、主键默认 `ID`
- [ ] 嵌入 `gorm.Model` / 自定义 `Base`；软删查不到已删行
- [ ] 常用标签：`size`、`not null`、`index`、`uniqueIndex`、`type`、`-`
- [ ] `Create` 单条与切片批量；`Select`/`Omit` 控制写入字段
- [ ] `First` 找不到返回 `ErrRecordNotFound`；`Find` 找不到是空切片
- [ ] struct 条件跳过零值；查 `0`/`false`/`""` 用 map 或表达式
- [ ] `Updates(struct)` 不更新零值；`Updates(map)` 可以；`Save` 全字段
- [ ] `Delete` 默认软删；`Unscoped` 物理删/查已删
- [ ] Has Many / Belongs To 两端怎么写 `foreignKey`
- [ ] `Preload` 解决 N+1；`Joins` 适合按关联过滤
- [ ] `Transaction(fn)` 出错自动回滚
- [ ] 钩子签名 `func(*gorm.DB) error`
- [ ] 用 Scopes 抽分页
- [ ] `FirstOrCreate` 的 Attrs vs Assign
- [ ] `Raw`/`Exec` 用 `?` 占位，禁止拼接
- [ ] AutoMigrate 不会删列、不会做复杂数据迁移

## 刻意不做

读写分离（Database Resolver）、Sharding、Prometheus、插件开发、GEN 代码生成、多态关联、单表继承、复合主键深挖。需要时直接查 [GORM 指南](https://gorm.io/zh_CN/docs/)。

## 下一步

学完复习清单后进入 [Go 第四阶段：综合 REST API 项目](../4.project)：用 GORM + Gin 做 User / Article / Todo 的真实落库 API。
