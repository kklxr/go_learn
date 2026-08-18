# Go 第四阶段 · JWT：注册登录与中间件鉴权

衔接 [`../4.project`](../4.project) 第一阶段（User / Article / Todo CRUD）。本目录是那份代码的**可运行升级版**：补上密码、JWT、鉴权中间件和资源归属。

> 第二阶段（viper / slog / 优雅退出）可以后补，不挡鉴权这条主线。RBAC 角色、Redis 黑名单留给更后面。

> 前置：[`../3.gin/中间件`](../3.gin/中间件) 的自定义中间件、`c.Set` / `c.Next`；以及 [`../4.project`](../4.project) 的分层。

## 本阶段你要能做到

1. 用 bcrypt 存密码哈希，接口永远不回明文、不回哈希
2. 实现注册、登录，签发 Access Token + Refresh Token
3. 写 Gin 鉴权中间件：校验 `Authorization: Bearer ...`，把 `user_id` 放进 Context
4. 写接口必须登录；改/删只能动自己的资源（401 vs 403）
5. 说清 JWT 无状态的代价：服务端无法单点作废，除非加黑名单（Redis 阶段）

## 目录里多了什么

```
4.1JWT/
├── README.md                      # 本文件：课程
├── cmd/server/main.go             # 组装 JWT Manager 并注入路由
├── internal/
│   ├── auth/                      # 【新】密码哈希 + JWT 签发/解析（不依赖 Gin）
│   ├── middleware/                # 【新】AuthRequired 中间件
│   ├── handler/auth.go            # 【新】/auth/register|login|refresh|me
│   ├── service/auth.go            # 【新】注册登录业务
│   └── router/router.go           # 公开读 / 鉴权写 分组
└── migrations/002_add_password_hash.sql
```

读代码顺序（约 1～2 天）：

1. `internal/model/user.go` — `PasswordHash` 与 `json:"-"`
2. `internal/auth/password.go` → `jwt.go`
3. `internal/service/auth.go`
4. `internal/middleware/auth.go`（对照 3.gin 自定义中间件）
5. `internal/router/router.go` 公开组 vs 保护组
6. `internal/service/service.go` 里的 `ensureOwner`

---

## 六课

### 第 1 课：密码只存哈希

- 明文密码只存在「请求体这一跳」，入库前 `bcrypt.GenerateFromPassword`
- 校验用 `CompareHashAndPassword`（恒定时间比较）
- 登录失败统一文案「用户名或密码错误」，不要拆成「用户不存在」——防账号枚举
- bcrypt 明文上限 72 字节，所以 `RegisterInput` 限制 `max=72`

### 第 2 课：注册 / 登录

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| POST | `/api/v1/auth/register` | 无 | 创建用户并立刻返回 Token |
| POST | `/api/v1/auth/login` | 无 | 校验密码后返回 Token |
| GET | `/api/v1/auth/me` | Access | 验证中间件是否把 uid 放进 Context |

第一阶段的 `POST /users` 已去掉：没有密码的「创建用户」在鉴权阶段没有意义。

### 第 3 课：JWT 长什么样

JWT 是三段 Base64URL：`Header.Payload.Signature`，用 HS256 和服务器密钥签名。

本项目自定义 Claims：

- `uid` / `username`：是谁
- `typ`：`access` 或 `refresh`（防止拿 Refresh 去调写接口）
- `exp` / `iat`：过期与签发时间

密钥只留服务端。把 Token 交给前端后，**任何人持有都能冒充**，所以必须 HTTPS，且 Access 要短命。

### 第 4 课：鉴权中间件

对照 [`../3.gin/中间件/03_自定义中间件.go`](../3.gin/中间件/03_自定义中间件.go)：

1. 解析 `Authorization: Bearer <token>`
2. `jwt.ParseWithClaims` 验签、验过期、验 `typ=access`
3. `c.Set("user_id", claims.UserID)`，Handler 再取
4. 失败 `c.Error(401)` + `c.Abort()`，由全局 `ErrorHandler` 写成统一信封

路由分组（见 `router.go`）：

- **公开**：健康检查、列表/详情 GET、注册登录刷新
- **保护**：所有 POST / PUT / PATCH / DELETE，以及 `GET /auth/me`

### 第 5 课：401、403 与资源归属

| HTTP | 错误码 | 含义 | 例子 |
|------|--------|------|------|
| 401 | `UNAUTHORIZED` | 你是谁还没证明 | 没带 Token、Token 过期、签名不对 |
| 403 | `FORBIDDEN` | 证明了，但没权限 | alice 去改 bob 的文章 |

创建文章/待办时 **不再接收 body 里的 `user_id`**，一律用 JWT 里的 uid，否则客户端可以伪造归属。

### 第 6 课：Access + Refresh

| Token | 默认 TTL | 用途 |
|-------|----------|------|
| Access | 2h（学习方便；生产建议 15m） | 调业务接口 |
| Refresh | 7d | 只允许 `POST /auth/refresh` 换一对新 Token |

无状态 JWT **无法真正作废**旧 Refresh：旧的在过期前仍能换新票。要做登出/踢人，需要把 jti 放进 Redis 黑名单——那是第五阶段的事。本课先把双 Token 跑通。

---

## API 一览（`/api/v1`）

| 方法 | 路径 | 鉴权 | 说明 |
|------|------|------|------|
| GET | `/health` | 无 | 健康检查（不在 /api/v1 下） |
| POST | `/auth/register` | 无 | 注册 |
| POST | `/auth/login` | 无 | 登录 |
| POST | `/auth/refresh` | 无（body 带 refresh_token） | 换票 |
| GET | `/auth/me` | Access | 当前用户 |
| GET | `/users` `/users/:id` | 无 | 用户列表/详情 |
| PUT | `/users/:id` | Access + 本人 | 改资料 |
| DELETE | `/users/:id` | Access + 本人 | 软删自己 |
| GET | `/articles` `/articles/:id` | 无 | 文章读 |
| POST | `/articles` | Access | 创建（归属=当前用户） |
| PUT/DELETE | `/articles/:id` | Access + 作者 | 改/删 |
| GET | `/todos` `/todos/:id` | 无 | 待办读 |
| POST | `/todos` | Access | 创建 |
| PUT/PATCH/DELETE | `/todos/:id` | Access + 主人 | 改/标记/删 |

统一响应信封与第一阶段相同。本阶段新增错误码：`UNAUTHORIZED`、`FORBIDDEN`。

---

## 快速启动

**1. 启动 MySQL**（若 `4.project` 的容器已在跑，跳过）

```bash
cd 4.1JWT
docker compose up -d
```

**2. 复制环境变量（可选）**

```bash
copy .env.example .env
```

**3. 启动 API**

```bash
go mod download
$env:SEED="true"; go run ./cmd/server
```

演示账号：`alice` / `bob`，密码均为 `password123`。

若复用了第一阶段已经有数据的库，AutoMigrate 会给 `users` 补 `password_hash` 列；`SEED=true` 会给 alice/bob 补上哈希。

**4. 可视化调试**

仓库根目录：[4.1JWT接口体验.html](../4.1JWT接口体验.html)

Whistle 规则与第一阶段相同：

```text
http://localhost:5500/api8080/ http://127.0.0.1:8080/
```

**5. curl 走通一遍**

```bash
# 登录
curl -X POST http://localhost:8080/api/v1/auth/login ^
  -H "Content-Type: application/json" ^
  -d "{\"username\":\"alice\",\"password\":\"password123\"}"

# 把返回的 access_token 填到下面（PowerShell 可先 $t="eyJ..."）
curl http://localhost:8080/api/v1/auth/me ^
  -H "Authorization: Bearer 这里换成 access_token"

# 不带 Token 创建文章 → 401
curl -X POST http://localhost:8080/api/v1/articles ^
  -H "Content-Type: application/json" ^
  -d "{\"title\":\"未登录\",\"content\":\"应该 401\"}"

# 带 Token 创建（user_id 由服务端从 JWT 取出）
curl -X POST http://localhost:8080/api/v1/articles ^
  -H "Authorization: Bearer 这里换成 access_token" ^
  -H "Content-Type: application/json" ^
  -d "{\"title\":\"Hello JWT\",\"content\":\"归属当前用户\"}"

# 用 Refresh 换新票
curl -X POST http://localhost:8080/api/v1/auth/refresh ^
  -H "Content-Type: application/json" ^
  -d "{\"refresh_token\":\"这里换成 refresh_token\"}"
```

Linux/macOS 把 `^` 换成 `\`。

建议再开一个终端用 bob 登录，拿 bob 的 Token 去改 alice 的文章，预期 **403**。

---

## 安全要点（本阶段就要记住）

1. `JWT_SECRET` 生产必须是长随机串，泄露等于任何人能伪造任意用户
2. Access Token 放 `Authorization` 头，不要放 URL query（会进日志/Referer）
3. 写接口的归属以服务端 JWT 为准，绝不信任 body 里的 `user_id`
4. 401 ≠ 403：没登录和没权限是两件事
5. 无存储 JWT 做不了可靠登出；需要吊销时再上 Redis 黑名单

## 本阶段刻意不做

- RBAC（admin / user 角色）
- 改密码、邮箱验证、登录限流
- Refresh Token 落库或 Redis 吊销
- viper / slog / 优雅退出（第二阶段）

练习（做完对照复习清单）：

- [ ] 给 `PUT /auth/password` 做「旧密码 + 新密码」
- [ ] Access 过期后自动调 `/auth/refresh`（HTML 页或自己写脚本）
- [ ] 用 bob 改 alice 的待办，确认 403；不带 Token 改，确认 401

## 复习清单

- [ ] 能画出：登录 → 签发双 Token → 中间件验 Access → Handler 取 uid → Service 校验归属
- [ ] 能解释 bcrypt 为什么比 MD5/SHA256 存密码更合适
- [ ] 能说出 Access 短、Refresh 长的原因
- [ ] 能独立加一个「必须登录才能 GET /todos」的路由组
- [ ] 知道无状态 JWT 为什么没法立刻作废

## 与前后阶段的关联

| 已学 | 本阶段用法 |
|------|------------|
| `3.gin` 自定义中间件 | `middleware.AuthRequired` 的 Set / Next / Abort |
| `3.gin` BasicAuth | 对比：BasicAuth 是账号密码，JWT 是签过名的票据 |
| `4.project` 分层 | 鉴权在中间件，归属判断在 Service，Handler 不写 if user_id |
| 后续 Redis | Token 黑名单、登录限流 |
| 后续 RBAC | 在 Claims 里加 role，另写 RequireAdmin 中间件 |
