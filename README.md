# 日志聚合平台 (LogAggregationPlatform)

## 项目简介

日志聚合平台是一个基于 Go 语言开发的生产级日志聚合与分析系统，提供日志采集、全文搜索、告警规则、日志可视化以及保留策略管理等核心功能。

## 技术栈

- **后端**: Go 1.22 + Gin 框架
- **前端**: Go html/template + Bootstrap 5 CDN + Chart.js
- **数据库**: SQLite (modernc.org/sqlite)
- **认证**: JWT (golang-jwt/jwt/v5)
- **密码加密**: bcrypt

## 功能特性

- 多源日志采集与批量接入
- 日志级别分类与过滤
- 全文关键词搜索
- 灵活的告警规则引擎（阈值 + 时间窗口）
- 日志保留策略管理（按级别、天数自动清理）
- 可视化仪表盘（Chart.js 图表）
- RESTful API 接口
- 用户认证与权限管理
- 种子数据自动初始化

## 快速开始

### 环境要求

- Go 1.22+
- GCC (用于编译 SQLite CGO 依赖)

### 本地运行

```bash
cd repo
go mod tidy
go run main.go
```

服务默认运行在 `http://localhost:8080`

### 默认账号

| 用户名 | 密码 | 角色 |
|--------|------|------|
| admin  | admin123 | 管理员 |
| user   | user123  | 普通用户 |

### Docker 部署

```bash
docker build -t logaggr -f Dockerfile .
docker run -p 8080:8080 logaggr
```

## 项目结构

```
repo/
├── main.go                   # 入口文件
├── go.mod                    # Go 模块依赖
├── config/
│   └── config.go             # 配置管理
├── database/
│   └── database.go           # 数据库初始化与迁移
├── models/
│   ├── user.go               # 用户模型
│   ├── log_entry.go          # 日志条目模型
│   ├── log_source.go         # 日志源模型
│   ├── alert_rule.go         # 告警规则模型
│   ├── alert_event.go        # 告警事件模型
│   ├── retention_policy.go   # 保留策略模型
│   └── search_query.go       # 搜索查询模型
├── handlers/
│   ├── auth_handler.go       # 认证处理器
│   ├── log_handler.go        # 日志处理器
│   ├── source_handler.go     # 日志源处理器
│   ├── alert_handler.go      # 告警处理器
│   ├── retention_handler.go  # 保留策略处理器
│   ├── search_handler.go     # 搜索处理器
│   └── dashboard_handler.go  # 仪表盘处理器
├── services/
│   ├── auth_service.go       # 认证服务
│   ├── log_service.go        # 日志服务
│   ├── source_service.go     # 日志源服务
│   ├── alert_service.go      # 告警服务
│   ├── retention_service.go  # 保留策略服务
│   └── search_service.go     # 搜索服务
├── middleware/
│   ├── auth.go               # JWT 认证中间件
│   └── logger.go             # 日志中间件
├── seed/
│   └── seed.go               # 种子数据
├── templates/
│   ├── layout.html           # 布局模板
│   ├── index.html            # 首页
│   ├── login.html            # 登录页
│   ├── dashboard.html        # 仪表盘
│   ├── search.html           # 搜索页
│   ├── logs/                 # 日志模板
│   ├── sources/              # 日志源模板
│   ├── alerts/               # 告警模板
│   └── retention/            # 保留策略模板
└── static/
    ├── css/style.css         # 样式
    └── js/
        ├── main.js           # 主脚本
        └── charts.js         # 图表脚本
```

## API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/logs/ingest | 单条日志接入 |
| POST | /api/logs/batch | 批量日志接入 |
| GET | /api/logs | 日志列表查询 |
| GET | /api/logs/stats | 日志统计 |
| POST | /api/search | 全文搜索 |
| GET | /api/alerts/check | 触发告警检查 |

## 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| SERVER_PORT | 8080 | 服务端口 |
| DATABASE_DSN | file:logaggr.db?cache=shared&_journal_mode=WAL | 数据库连接 |
| JWT_SECRET | logaggr-secret-key-change-in-production | JWT 密钥 |
| ADMIN_USER | admin | 管理员用户名 |
| ADMIN_PASS | admin123 | 管理员密码 |

## 许可证

MIT License