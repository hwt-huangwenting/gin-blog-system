# Gin 博客系统

一个基于 Gin 的服务端渲染（SSR）博客系统：文章发布与编辑、评论、附件上传、标题搜索与基于会话的登录鉴权，全部用分层结构组织，按业务模块切分。

写它的目的很具体：**把「表单 → 会话 → 权限 → 数据访问」这条链路完整走一遍**，并用真实的项目结构回答一个问题——一个 Go Web 项目在代码量增长之后，应该怎样分层才不至于变成一堆 handler。

![架构图](docs/architecture.svg)

## 功能

- **用户体系**：注册 / 登录 / 退出，bcrypt 加密口令，Cookie 会话
- **文章**：发布、编辑、删除、详情页；支持一次上传多个附件（图片直接内嵌渲染）
- **评论**：登录用户对文章发表评论、删除自己的评论
- **搜索**：按标题模糊搜索，结果页显示命中数量
- **个人资料**：修改昵称与头像；未设置头像时按邮箱哈希生成 DiceBear 头像
- **表单体验**：校验失败时通过 Session 回填旧输入与错误信息（`pkg/old`、`pkg/errors`）
- **运维命令**：数据库迁移、种子数据、清库、口令加密自检

## 技术栈

| 层次 | 选型 |
|---|---|
| 语言 / 框架 | Go 1.18+ · Gin 1.9 |
| 路由与中间件 | Gin Engine，自定义 `IsAuth` / `IsGuest` |
| 模板 | Go `html/template`（`LoadHTMLGlob`，服务端渲染） |
| ORM | GORM 1.25 + MySQL 驱动 |
| 会话 | `gin-contrib/sessions` + Cookie store |
| 配置 | Viper 读取 `config/config.yml` |
| CLI | Cobra 子命令 |
| 口令 | `golang.org/x/crypto/bcrypt`（cost 12） |
| 前端资源 | Bootstrap + Mediumish 主题（静态 `assets/`） |

## 架构

分层是 **Controller → Service → Repository → GORM**，依赖只朝一个方向，跨层不回头：

- **Controller** 只做 HTTP 相关的事：绑定与校验请求、调用 Service、渲染模板或重定向。
- **Service** 承载业务规则，返回 `responses` 结构而不是裸模型，避免模板直接绑到数据库字段上。
- **Repository** 封装查询，向上只暴露接口（`ArticleRepositoryInterface`），预加载 `User` / `Comments` / `Files` 以避免 N+1。
- **模块** 按业务切分（`user` / `article` / `home` / `search`），每个模块自带 controllers、services、repositories、routes、models、requests、responses、html。新增一个业务域只需要新建一个目录，路由在 `internal/providers/routes` 里挂一行。

启动顺序集中在 `pkg/bootstrap`（配置 → 数据库 → 路由 → 会话 → 静态资源 → 模板 → 注册路由 → 监听），任何一步失败立即退出，而不是带着半初始化状态对外提供服务。

## 快速开始

环境要求：Go 1.18+、MySQL 5.7+。

```bash
# 1. 安装依赖
go mod download

# 2. 配置数据库（改这三项即可）
#    config/config.yml ->  db.username / db.password / db.name

# 3. 建库并迁移表结构（需要先在 MySQL 中创建空库 hwt_blog）
go run main.go migrate

# 4. 写入种子数据：3 个用户 + 示例文章
go run main.go seed

# 5. 启动服务（默认 http://localhost:8080）
go run main.go serve
```

种子账号：`alice@example.com` / `bob@example.com` / `carol@example.com`，口令均为 `secret`。

> 所有命令都从**项目根目录**执行——配置路径、模板与静态资源都按相对路径解析。

### 环境变量

| 变量 | 说明 |
|---|---|
| `SESSION_SECRET` | 会话签名密钥。未设置时每次启动随机生成，重启后需重新登录；生产环境务必显式配置 |

## 命令

| 命令 | 作用 |
|---|---|
| `go run main.go serve` | 启动 HTTP 服务（host / port 读配置文件） |
| `go run main.go migrate` | `AutoMigrate` 用户、文章、评论、附件四张表 |
| `go run main.go seed` | 写入示例用户与文章 |
| `go run main.go clean` | 清空文章与用户数据 |
| `go run main.go check-password` | 抽查库中口令是否为 bcrypt 格式 |

## 路由

| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| GET | `/` | — | 首页（推荐文章 + 列表） |
| GET | `/search?q=` | — | 标题搜索 |
| GET | `/articles/:id` | — | 文章详情（含评论、附件） |
| GET | `/articles/create` | 登录 | 发布页 |
| POST | `/articles/store` | 登录 | 创建文章（多文件上传） |
| GET | `/articles/edit/:id` | 登录 | 编辑页 |
| POST | `/articles/update/:id` | 登录 | 更新文章 |
| POST | `/articles/delete/:id` | 登录 | 删除文章 |
| POST | `/articles/:id/comments` | 登录 | 发表评论 |
| POST | `/articles/:id/comment/:comment_id/delete` | 登录 | 删除评论 |
| GET / POST | `/login` | 游客 | 登录页 / 提交 |
| GET / POST | `/register` | 游客 | 注册页 / 提交 |
| POST | `/logout` | 登录 | 退出 |
| GET | `/profile` | 登录 | 个人资料 |
| POST | `/profile/update` | 登录 | 更新昵称 / 头像 |

`IsAuth` 对受保护路由做「Session → 用户 ID → 查库」校验，失效则 302 到 `/login`；`IsGuest` 反向使用，已登录用户访问登录页会被送回首页。

## 目录结构

```
gin-blog-system/
├── main.go                      # 入口，交给 cmd.Execute()
├── cmd/                         # Cobra 子命令：serve / migrate / seed / clean / check-password
├── config/                      # 配置结构与 config.yml
├── internal/
│   ├── modules/                 # 业务模块
│   │   ├── user/                # 认证、个人资料
│   │   ├── article/             # 文章、评论、附件
│   │   ├── home/                # 首页
│   │   └── search/              # 搜索结果页
│   ├── middlewares/             # IsAuth / IsGuest
│   ├── handlers/                # 跨模块的搜索处理器
│   ├── providers/routes/        # 路由汇总注册
│   ├── database/                # migration / seeder
│   └── templates/               # 布局与 404 / 500 页
├── pkg/                         # 与业务无关的通用能力
│   ├── bootstrap/               # 启动编排
│   ├── config/  database/       # 配置与连接
│   ├── sessions/  html/  static/# 会话、模板、静态资源
│   ├── upload/                  # 文件落盘（类型白名单 + 10MB 限制 + 重命名）
│   ├── errors/  old/  converters/# 表单错误与旧值回填
│   ├── password/                # bcrypt 封装
│   └── routing/                 # gin.Engine 持有与监听
├── assets/                      # Bootstrap / Mediumish 静态资源
├── uploads/files/               # 上传目录（内容不入库）
└── docs/architecture.svg        # 架构图
```

## 设计取舍

**为什么用 Session 而不是 JWT**
这是一个服务端渲染的多页应用，页面本身就是服务端生成的，客户端没有独立的 API 消费方。Cookie 会话天然适配「浏览器携带凭证」的场景，且能直接在服务端注销——JWT 的免状态优势在这里换不来收益，反而要多处理失效与刷新。

**为什么是模块化单体而不是微服务**
业务域之间共享同一套用户与文章数据，拆服务只会把一次内存调用变成一次网络调用，还引入分布式事务。模块边界保证「改一个业务不动其他模块」，同时保留单库事务。

**为什么 Service 返回 responses 而不是模型**
模板直接绑 GORM 模型时，任何一次字段改名都会击穿到 HTML；`responses` 层把「对外形状」固定下来，也让 Service 可以在不泄漏数据库结构的前提下裁剪字段。

**为什么上传要重命名**
原始文件名不可信（可能包含路径分隔符或重名覆盖），统一改为纳秒时间戳 + 白名单后缀，并限制 10MB，避免任意文件落盘。

## 安全实践

- 口令只存 bcrypt 哈希（cost 12），`check-password` 命令可自检库中格式
- 数据库访问统一走 GORM 参数绑定，不拼接 SQL
- 会话密钥从 `SESSION_SECRET` 读取，仓库中不保存任何可用的密钥
- 上传限制扩展名白名单与大小，文件写入随机化文件名
- 模板使用 `html/template`，默认对输出做转义

## 已知限制

- 表单未接入 CSRF token，生产环境应补充（如 `gorilla/csrf` 或 SameSite=Lax + 双提交 Cookie）
- Cookie 会话为单机模式，多实例部署需要换成 Redis 等集中式 store
- 搜索为 `LIKE '%q%'`，数据量增大后应替换为全文索引
- 上传只校验扩展名，未做文件头（magic number）校验
- 列表页暂无分页，`List(limit)` 以固定条数截断

## License

MIT
