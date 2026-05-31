# Gin 博客系统

基于 Gin 框架的博客系统后端，Go语言期末项目。

## 技术栈

- **后端框架：** Go / Gin
- **模板引擎：** Go Template
- **数据库：** MySQL
- **会话管理：** gorilla/sessions + Cookie
- **文件上传：** 本地存储

## 功能

- 用户注册/登录（bcrypt 密码加密、Session 会话管理）
- 文章的增删改查（CRUD）
- 文件上传（图片/文档）
- 评论功能
- 管理员后台

## 项目结构

```
hwt_BlogProject/
├── config/          # 配置文件
├── cmd/             # 入口文件
├── internal/        # 内部模块
│   ├── handler/     # 请求处理器
│   ├── middleware/  # 中间件
│   └── model/       # 数据模型
├── pkg/             # 公共包
│   ├── database/    # 数据库连接
│   └── sessions/    # Session 初始化
├── assets/          # 静态资源
└── uploads/files/   # 上传文件
```

## 运行

```bash
# 1. 修改配置文件 config/config.yml 中的数据库连接信息

# 2. 安装依赖
go mod download

# 3. 运行
go run main.go
```

## 数据库

导入 `hwt_blog.sql` 初始化数据库表结构和测试数据。
