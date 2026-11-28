# 🦫 Beaver Server Social — 海狸 IM 圈子与动态服务

> 开发与 AI 协作请先读 **[中文工程手册](docs/README.md)** 与 **[AGENTS.md](AGENTS.md)**：`.api` 是 HTTP 契约事实源，先改 `app/social/social_api/api/*.api`，再用本仓 `template/` 生成 handler/routes/types。

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Version](https://img.shields.io/badge/version-3.0.4-blue.svg)](VERSION)
[![Go](https://img.shields.io/badge/go-1.26.8-blue.svg)](https://golang.org/)
[![Go-Zero](https://img.shields.io/badge/Go--Zero-v1.7.4-green.svg)](https://github.com/zeromicro/go-zero)
[![QQ群](https://img.shields.io/badge/QQ群-1013328597%2B-blue.svg)](https://qm.qq.com/q/82rbf7QBzO)

> **海狸 IM 社交独立仓** — 单进程 `social_api` 承载圈子（Circle）与朋友圈动态（Moment），按域物理分库（`beaver_circle` / `beaver_moment`），为移动端与桌面端提供完整的社交内容与同步能力。
>
> **独立可选增值服务**：本仓属于 `beaver-server-package` 下的可选扩展服务；核心仓 [beaver-server](https://github.com/beaver-im/beaver-server) 自身即可形成完整 IM 闭环，**未部署本服务时核心 IM 仍可正常使用**。

**当前版本：[3.0.4](VERSION)**（以仓库根目录 [`VERSION`](VERSION) 为准）

[English](README_EN.md) | [中文](README.md)

---

## ✨ 核心能力

- 🔵 **圈子社区（Circle）** — 圈子创建与资料、成员管理、加入申请与邀请、圈子帖子/评论/点赞及版本增量同步
- 📸 **朋友圈动态（Moment）** — 动态发布、列表检索、评论与点赞互动
- 🔐 **统一机器票鉴权** — 保护面挂 `JwtS2s`（受众 `social:internal`），`machine/v1/token` 凭据换票

## 🛠️ 技术栈

| 类别 | 技术 | 说明 |
|------|------|------|
| 语言 / 框架 | Go 1.26.8 + Go-Zero v1.7.4 | 单进程 `social_api` |
| 数据存储 | MySQL 8.0（GORM）+ Redis 6.0 | 单进程按域隔离双库：`beaver_circle`、`beaver_moment` |
| 异步与发现 | RocketMQ + ETCD 3.5 | 圈子同步与事件通知（VersionGen + MQ）、服务发现 |
| 跨仓通信 | HTTP S2S（`remote/server`） | 直连 A 主体内网地址 |

## 🏗️ 服务架构与边界

| 服务 | 端口 | 数据库 | 路由前缀 | 说明 |
|------|-----:|--------|----------|------|
| `social_api` | 22100 | `beaver_circle`、`beaver_moment` | `/beaver-social/api/social/<group>/v1/*` | 单进程承载 `circle` / `moment` / `post` / `comment` / `machine` |

```text
客户端 (Flutter / Electron) / 管理端
  └──► gateway_api :20800 ──► social_api :22100
                                 ├──► DB       → MySQL (beaver_circle) + Redis + RocketMQ
                                 ├──► MomentDB → MySQL (beaver_moment)
                                 └──► remote/server (S2S HTTP) ──► beaver-server
```

- **单进程按域双库**：`DB` 连 `beaver_circle`，`MomentDB` 连 `beaver_moment`；禁止跨库 SQL/JOIN 或把两个连接放进同一 GORM 事务。
- **构造期 fail-closed**：`S2S.Secret`、`S2S.Clients` 或 `RemoteProxy.Beaver.Services` 缺失时直接 panic。

## 📁 项目结构

```text
beaver-server-social/
├── app/social/
│   ├── social_api/            # 社交 HTTP 服务（api/、etc/、internal/、social.go）
│   └── social_models/         # 圈子与动态数据模型
├── common/                    # 公共常量、身份、响应与拦截器
├── commonconfig/              # 公共配置与出站地址注册
├── core/                      # MySQL / Redis / RocketMQ / ETCD / VersionGen 封装
├── middleware/                # HTTP 中间件
├── remote/                    # 跨仓出站客户端（server）
├── types/                     # remote 请求与响应 DTO
├── utils/                     # 日志（beaverlog）、JWT、S2S 等工具
├── template/                  # 本仓定制 goctl 代码生成模板
├── deploy/                    # Dockerfile、Compose 与配置脚本
├── build/                     # 构建与本地启动脚本
├── docs/                      # 工程手册（6 章 + 目录 / 术语）
├── scripts/                   # 文档一致性检查脚本
└── main.go                    # 独立建库初始化工具：go run main.go -db
```

## 🚀 快速开始

本仓自包含，无需在同级放置 `beaver-server`：

```bash
git clone https://github.com/beaver-im/beaver-server-social.git
cd beaver-server-social
go mod tidy
```

### 1. 初始化双库与表结构

需先准备好 MySQL（默认连接见 `main.go`），执行后会初始化 `beaver_circle` 与 `beaver_moment` 两套库表：

```bash
go run main.go -db
```

### 2. 编译与测试

```bash
go build ./...
go test ./...
```

### 3. 契约代码生成

修改 `app/social/social_api/api/*.api` 后，在 `app/social/social_api` 目录执行：

```bash
cd app/social/social_api
goctl api go -api social_api.api -dir . --home ../../../template
```

## 📚 文档与资源

- 📖 **工程手册**: [docs/README.md](docs/README.md)（架构 / 目录 / 契约 / 数据 / 构建 / 决策记录）
- 📖 **文档站**: [https://wsrh8888.github.io/beaver-docs/](https://wsrh8888.github.io/beaver-docs/)
- 📝 [变更记录](CHANGELOG.md) · [安全策略](SECURITY.md)
- 💬 **QQ 群**: [1013328597](https://qm.qq.com/q/82rbf7QBzO)

## 🔗 相关项目

| 类别 | 项目 | 仓库地址 | 说明 |
|------|------|----------|------|
| **主仓** | beaver-server | [GitHub](https://github.com/beaver-im/beaver-server) | 后端微服务主仓 |
| **客户端** | beaver-flutter | [GitHub](https://github.com/beaver-im/beaver-flutter) | 移动端（Flutter） |
| | beaver-desktop | [GitHub](https://github.com/beaver-im/beaver-desktop) | 桌面端（Electron） |
| | beaver-web-manager | [GitHub](https://github.com/beaver-im/beaver-web-manager) | 后台管理系统 |
| | beaver-web-oauth | [GitHub](https://github.com/beaver-im/beaver-web-oauth) | OAuth 授权登录 |
| **服务端子包** | beaver-server-social | [GitHub](https://github.com/beaver-im/beaver-server-social) | 圈子与动态服务（本仓库） |
| | beaver-server-ai | [GitHub](https://github.com/beaver-im/beaver-server-ai) | AI Agent 服务（Python） |
| | beaver-server-backend | [GitHub](https://github.com/beaver-im/beaver-server-backend) | 后台管理接口 `backend_admin` |
| | beaver-server-call | [GitHub](https://github.com/beaver-im/beaver-server-call) | 音视频通话服务（LiveKit） |
| | beaver-server-observability | [GitHub](https://github.com/beaver-im/beaver-server-observability) | 日志与可观测性服务 |
| | beaver-server-online | [GitHub](https://github.com/beaver-im/beaver-server-online) | 在线文档服务（HTTP + Yjs WS） |
| | beaver-server-open | [GitHub](https://github.com/beaver-im/beaver-server-open) | 开放平台 / 机器人服务 |

## 🤝 贡献指南

欢迎通过 Issue / Pull Request 参与贡献，详见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 📄 开源协议与免责声明

本项目基于 [MIT](LICENSE) 协议开源，详见 [LICENSE](LICENSE)。

- 闭源自用商用、二次开源均可免费，但须保留根目录 `LICENSE` 与源码版权注释，上线前端须保留「基于 海狸 IM (Beaver IM)」署名
- 闭源交付第三方、去掉署名或对外 SaaS 收费运营请采购商业授权

完整免责与署名规范：[LEGAL.md](LEGAL.md)
商业授权说明：[版权与商业授权](https://wsrh8888.github.io/beaver-docs/community/license.html)
联系：[751135385@qq.com](mailto:751135385@qq.com)

## ⭐ Star 历史

[![Star History Chart](https://api.star-history.com/svg?repos=beaver-im/beaver-server-social&type=Date)](https://star-history.com/#beaver-im/beaver-server-social&Date)
