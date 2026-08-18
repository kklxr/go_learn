# Go 第四阶段：综合 REST API 项目

衔接 [`../1.base`](../1.base) → [`../2.backend`](../2.backend) → [`../3.gin`](../3.gin) → [`../3.gorm`](../3.gorm)，把零散示例拼成一个**可运行、可扩展、可部署**的后端服务。

> **GORM 零基础请先学 [`../3.gorm`](../3.gorm)**，再回来读本目录的 `model/` 与 `repository/`。

> 项目主题：**用户 + 文章 + 待办** 三资源 REST API，逐步覆盖数据库、分层架构、鉴权、测试、部署。

## 项目目标

学完本目录全部阶段后，你应能：

1. 用 GORM + MySQL 完成 CRUD，理解迁移与软删除
2. 按 Handler → Service → Repository 分层组织代码
3. 实现 JWT 鉴权（见 [`../4.1JWT`](../4.1JWT)）
4. 编写单元测试与 HTTP 集成测试（后续阶段）
5. 用 Docker 一键启动 app + MySQL + Redis（后续阶段）

## 目录结构

```
4.project/
├── README.md                 # 本文件：大纲 + 各阶段说明
├── go.mod
├── docker-compose.yml        # MySQL 开发环境
├── .env.example              # 环境变量示例
├── cmd/server/main.go        # 程序入口
├── internal/
│   ├── config/               # 配置读取
│   ├── database/             # GORM 连接与迁移
│   ├── model/                # 数据模型（实体）
│   ├── repository/           # 数据库访问层
│   ├── service/              # 业务逻辑层
│   ├── handler/              # HTTP 处理层
│   └── router/               # 路由注册
└── migrations/               # SQL 迁移脚本（对照学习用）
```

## 学习阶段总览

| 阶段 | 主题 | 状态 | 产出 |
|------|------|------|------|
| **一** | 数据库与 CRUD | ✅ 已实现 | GORM + MySQL，User/Article/Todo 全 CRUD |
| 二 | 项目结构与工程化 | 待做 | viper 配置、slog 日志、优雅退出 |
| **三** | 认证与授权 | ✅ 见 [`../4.1JWT`](../4.1JWT) | JWT 注册登录、中间件鉴权、资源归属 |
| 四 | 测试 | 待做 | 单元测试、httptest 集成测试 |
| 五 | Redis 与缓存 | 语法课 ✅ [`../5.redis`](../5.redis)；接入待做 | 热点缓存、Redis 限流、Token 黑名单 |
| 六 | 部署与文档 | 待做 | Dockerfile、Swagger、健康检查 |

---

## 第一阶段：数据库与 CRUD（当前）

前置：[GORM 从零到常用](../3.gorm)（模型、CRUD、关联、软删、Repository）。

### 学习目标

1. 理解 GORM 模型、关联、软删除
2. 掌握 Handler → Service → Repository 分层
3. 复用 Gin 阶段的统一响应信封与 limit/offset 分页
4. 用 docker-compose 启动 MySQL，完成真实落库

### 技术选型

| 组件 | 选择 | 说明 |
|------|------|------|
| Web 框架 | Gin | 与第三阶段一致 |
| ORM | GORM | 上手快，社区大 |
| 数据库 | MySQL 8 | docker-compose 提供 |
| 迁移 | AutoMigrate + SQL 脚本 | 第一阶段用 AutoMigrate 自动建表；`migrations/` 下 SQL 供对照 `database/sql` |

### 数据模型

```
User (用户)
  ├── id, username, email, created_at, updated_at, deleted_at
  ├── has many → Article
  └── has many → Todo

Article (文章)
  ├── id, user_id, title, content, created_at, updated_at, deleted_at
  └── belongs to → User

Todo (待办)
  ├── id, user_id, title, done, created_at, updated_at, deleted_at
  └── belongs to → User
```

### API 端点（`/api/v1`）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/health` | 健康检查 |
| GET | `/users` | 用户列表（分页） |
| POST | `/users` | 创建用户 |
| GET | `/users/:id` | 用户详情 |
| PUT | `/users/:id` | 更新用户 |
| DELETE | `/users/:id` | 软删除用户 |
| GET | `/users/:id/articles` | 某用户的文章列表 |
| GET | `/articles` | 文章列表（分页，可按 user_id 过滤） |
| POST | `/articles` | 创建文章 |
| GET | `/articles/:id` | 文章详情 |
| PUT | `/articles/:id` | 更新文章 |
| DELETE | `/articles/:id` | 软删除文章 |
| GET | `/todos` | 待办列表（分页，可按 user_id、done 过滤） |
| POST | `/todos` | 创建待办 |
| GET | `/todos/:id` | 待办详情 |
| PUT | `/todos/:id` | 更新待办 |
| PATCH | `/todos/:id/done` | 标记完成/未完成 |
| DELETE | `/todos/:id` | 软删除待办 |

### 统一响应格式

```json
{
  "success": true,
  "data": { ... },
  "meta": { "limit": 20, "offset": 0, "total": 100 }
}
```

错误时：

```json
{
  "success": false,
  "error": { "code": "NOT_FOUND", "message": "resource not found" }
}
```

### 可视化调试（推荐）

仓库根目录提供了配套 HTML 页面：[4.project接口体验.html](../4.project接口体验.html)

用 Live Server 或 `python -m http.server 5500` 打开，Whistle 规则：

```text
http://localhost:5500/api8080/ http://127.0.0.1:8080/
```

页面内含第一阶段学习路线摘要；零基础 MySQL 也可先「点按钮看响应 + 看终端 SQL」再读源码。

### 快速启动

**1. 启动 MySQL**

```bash
cd 4.project
docker compose up -d
```

**2. 复制环境变量（可选，默认值已对齐 docker-compose）**

```bash
copy .env.example .env
```

**3. 启动 API 服务**

```bash
go mod download
go run ./cmd/server
```

服务默认监听 `:8080`。首次启动会自动 **AutoMigrate** 建表；若设置 `SEED=true` 会插入演示数据。

**4. 验证接口**

```bash
# 健康检查
curl http://localhost:8080/health

# 创建用户
curl -X POST http://localhost:8080/api/v1/users ^
  -H "Content-Type: application/json" ^
  -d "{\"username\":\"alice\",\"email\":\"alice@example.com\"}"

# 用户列表
curl "http://localhost:8080/api/v1/users?limit=10&offset=0"

# 创建文章（user_id 填上一步返回的 id）
curl -X POST http://localhost:8080/api/v1/articles ^
  -H "Content-Type: application/json" ^
  -d "{\"user_id\":1,\"title\":\"Hello Go\",\"content\":\"First post\"}"

# 创建待办
curl -X POST http://localhost:8080/api/v1/todos ^
  -H "Content-Type: application/json" ^
  -d "{\"user_id\":1,\"title\":\"学习 GORM\"}"

# 标记待办完成
curl -X PATCH http://localhost:8080/api/v1/todos/1/done ^
  -H "Content-Type: application/json" ^
  -d "{\"done\":true}"
```

> Linux/macOS 把 `^` 换成 `\` 即可。

### 零基础 MySQL 怎么学第一阶段

不必先系统学完 MySQL 再写 Go——按下面顺序即可：

1. **先跑通**：`docker compose up -d` → `SEED=true go run ./cmd/server` → 打开根目录 [4.project接口体验.html](../4.project接口体验.html)，依次点健康检查、用户列表、创建用户。
2. **看 SQL 日志**：终端里 GORM 会打印 `SELECT` / `INSERT` / `UPDATE` / `DELETE`，对照 [migrations/001_init.sql](./migrations/001_init.sql) 理解表结构。
3. **记 5 条 SQL 心智**：`CREATE TABLE`（建表）、`INSERT`（POST）、`SELECT ... LIMIT/OFFSET`（GET 列表）、`UPDATE`（PUT）、软删（`deleted_at` 非空而非真删行）。
4. **读代码顺序**：`model/` → `repository/` → `service/` → `handler/` → `router/`（每层只问：这一层在干什么？）。
5. **练手**：用 HTML 页 DELETE 用户后再 GET（404）；创建文章时填错误 `user_id`（400）；最后自己加 Comment 资源。

Go 侧用的是 **GORM**（把 struct 映射成表），不是另一套 SQL 方言；SQL 本身仍是标准 MySQL 语法。

### 第一阶段复习清单

- [ ] 能解释 Handler / Service / Repository 各层职责
- [ ] 能说出 GORM 软删除与物理删除的区别
- [ ] 能写出 limit/offset 分页的 SQL 等价逻辑
- [ ] 能独立添加一个新资源（如 Comment）并走通 CRUD
- [ ] 知道 AutoMigrate 与 goose 迁移的适用场景

---

## 第二阶段预告：项目结构与工程化

- 用 **viper** 或环境变量统一管理配置
- 接入 **slog** 结构化日志
- `http.Server` 优雅退出（signal + Shutdown）
- 错误码集中管理、请求 ID 中间件

## 第三阶段：认证与授权

已拆到独立目录 **[`../4.1JWT`](../4.1JWT)**（本目录代码保持第一阶段纯 CRUD，方便对照）。

- bcrypt 密码哈希
- JWT Access Token + Refresh Token
- 鉴权中间件保护写操作，Service 校验资源归属

第二阶段工程化仍可后补，不挡鉴权主线。

## 第四～六阶段

见上方「学习阶段总览」表格；每完成一阶段在本 README 更新状态。

## 与前三阶段的关联

| 已学内容 | 在本项目中的用法 |
|----------|------------------|
| `2.backend` context / HTTP Server | 后续优雅退出、下游超时 |
| `3.gin` 统一响应、资源路由 | `internal/handler/response.go`、`router/` |
| `3.gin` 分页模式 | 列表接口 `?limit=&offset=` |
| `3.gin` AppError | `internal/handler/errors.go` |
| `3.gin` 数据绑定验证 | 创建/更新请求的 JSON 绑定 |
| `3.gorm` 模型/CRUD/关联/软删 | `internal/model`、`internal/repository`、`database.Connect` |

## 下一步

完成第一阶段练习后，进入 **[`../4.1JWT`](../4.1JWT)** 学习注册登录与中间件鉴权。第二阶段工程化可穿插进行。
