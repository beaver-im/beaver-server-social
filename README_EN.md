# 🦫 Beaver Server Social — Beaver IM Circles & Moments Service

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Version](https://img.shields.io/badge/version-3.0.4-blue.svg)](VERSION)
[![Go](https://img.shields.io/badge/go-1.26.8-blue.svg)](https://golang.org/)
[![Go-Zero](https://img.shields.io/badge/Go--Zero-v1.7.4-green.svg)](https://github.com/zeromicro/go-zero)
[![QQ Group](https://img.shields.io/badge/QQ-1013328597%2B-blue.svg)](https://qm.qq.com/q/82rbf7QBzO)

> **Standalone Beaver IM social service** — A single-process Go-Zero service (`social_api`) serving Circles and Moments across two isolated databases (`beaver_circle` and `beaver_moment`).
>
> **Optional Value-Added Service**: This repository is an independent, optional add-on under `beaver-server-package`. The core [beaver-server](https://github.com/beaver-im/beaver-server) is a self-contained IM closed loop—**core IM works normally without deploying this service**.

**Current version: [3.0.4](VERSION)** (see [`VERSION`](VERSION))

[English](README_EN.md) | [中文](README.md)

> For development and AI collaboration, read the [Chinese engineering handbook](docs/README.md) and [AGENTS.md](AGENTS.md). `.api` files under `app/social/social_api/api/` are the source of truth for HTTP contracts.

---

## 🌟 Key Features

- 🔵 **Circles** — Circle profiles, memberships, join requests, invitations, posts, comments, likes, and incremental sync
- 📸 **Moments** — Moment feeds, publishing, comments, and likes
- 🔐 **Unified S2S Auth** — Protected routes enforce `JwtS2s` (`social:internal`); `machine/v1/token` issues machine tokens

## 🛠️ Technology Stack

| Area | Technology | Notes |
|------|------------|-------|
| Language / Framework | Go 1.26.8 + Go-Zero v1.7.4 | Single-process `social_api` |
| Storage | MySQL 8.0 (GORM) + Redis 6.0 | Dual isolated DBs in one process: `beaver_circle`, `beaver_moment` |
| Async & Discovery | RocketMQ + ETCD 3.5 | Circle sync/events (VersionGen + MQ) and service discovery |
| Cross-Repo Calls | HTTP S2S (`remote/server`) | Direct internal S2S calls to `beaver-server` |

## 🏗️ Architecture & Service Boundary

| Service | Port | Databases | Route Prefix | Notes |
|---------|-----:|-----------|--------------|-------|
| `social_api` | 22100 | `beaver_circle`, `beaver_moment` | `/beaver-social/api/social/<group>/v1/*` | Single process serving `circle` / `moment` / `post` / `comment` / `machine` |

```text
Clients (Flutter / Electron) / Admin Console
  └──► gateway_api :20800 ──► social_api :22100
                                 ├──► DB       → MySQL (beaver_circle) + Redis + RocketMQ
                                 ├──► MomentDB → MySQL (beaver_moment)
                                 └──► remote/server (S2S HTTP) ──► beaver-server
```

- **Dual-DB isolation**: `DB` connects to `beaver_circle`, `MomentDB` connects to `beaver_moment`; cross-DB joins or shared transactions are prohibited.
- **Fail-closed startup**: missing `S2S.Secret`, `S2S.Clients`, or required `RemoteProxy.Beaver.Services` panics at startup.

## 📁 Project Structure

```text
beaver-server-social/
├── app/social/
│   ├── social_api/            # Social HTTP service (api/, etc/, internal/, social.go)
│   └── social_models/         # Circle and Moment data models
├── common/                    # Shared constants, identity, response, interceptors
├── commonconfig/              # Shared config and outbound registry
├── core/                      # MySQL / Redis / RocketMQ / ETCD / VersionGen clients
├── middleware/                # HTTP middleware
├── remote/                    # Outbound S2S client (server)
├── types/                     # Outbound request/response DTOs
├── utils/                     # Logging (beaverlog), JWT, S2S helpers
├── template/                  # Custom goctl templates
├── deploy/                    # Dockerfile, Compose, and deploy scripts
├── build/                     # Build and local start scripts
├── docs/                      # Engineering handbook (Chinese)
├── scripts/                   # Handbook validation scripts
└── main.go                    # Standalone DB init tool: go run main.go -db
```

## 🚀 Quick Start

This repository is self-contained and builds without `beaver-server` alongside it:

```bash
git clone https://github.com/beaver-im/beaver-server-social.git
cd beaver-server-social
go mod tidy
```

### 1. Initialize Databases

Ensure MySQL is running (see `main.go` for local DSN), then run to initialize both `beaver_circle` and `beaver_moment`:

```bash
go run main.go -db
```

### 2. Build & Test

```bash
go build ./...
go test ./...
```

### 3. Regenerate API Code

After editing `app/social/social_api/api/*.api`:

```bash
cd app/social/social_api
goctl api go -api social_api.api -dir . --home ../../../template
```

## 📚 Documentation & Resources

- 📖 [Engineering Handbook](docs/README.md) (Chinese)
- 📖 [Full Documentation](https://wsrh8888.github.io/beaver-docs/)
- 📝 [Changelog](CHANGELOG.md) · [Security Policy](SECURITY.md)
- 💬 [QQ Group: 1013328597](https://qm.qq.com/q/82rbf7QBzO)

## 🔗 Related Projects

| Group | Project | Repository | Description |
|-------|---------|------------|-------------|
| **Main** | beaver-server | [GitHub](https://github.com/beaver-im/beaver-server) | Core backend microservices |
| **Clients** | beaver-flutter | [GitHub](https://github.com/beaver-im/beaver-flutter) | Mobile client (Flutter) |
| | beaver-desktop | [GitHub](https://github.com/beaver-im/beaver-desktop) | Desktop client (Electron) |
| | beaver-web-manager | [GitHub](https://github.com/beaver-im/beaver-web-manager) | Admin web console |
| | beaver-web-oauth | [GitHub](https://github.com/beaver-im/beaver-web-oauth) | OAuth login portal |
| **Server Subrepos** | beaver-server-social | [GitHub](https://github.com/beaver-im/beaver-server-social) | Circles & moments (this repo) |
| | beaver-server-ai | [GitHub](https://github.com/beaver-im/beaver-server-ai) | AI Agent service (Python) |
| | beaver-server-backend | [GitHub](https://github.com/beaver-im/beaver-server-backend) | Admin APIs (`backend_admin`) |
| | beaver-server-call | [GitHub](https://github.com/beaver-im/beaver-server-call) | Audio/video call service (LiveKit) |
| | beaver-server-observability | [GitHub](https://github.com/beaver-im/beaver-server-observability) | Logging & observability service |
| | beaver-server-online | [GitHub](https://github.com/beaver-im/beaver-server-online) | Online docs (HTTP + Yjs WS) |
| | beaver-server-open | [GitHub](https://github.com/beaver-im/beaver-server-open) | Open platform & bots |

## 🤝 Contributing

Issues and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## 📄 License & Legal Disclaimer

Licensed under the [MIT License](LICENSE). See [LICENSE](LICENSE) and [LEGAL.md](LEGAL.md) for attribution and commercial licensing details.

Contact: [751135385@qq.com](mailto:751135385@qq.com)

## ⭐ Star History

[![Star History Chart](https://api.star-history.com/svg?repos=beaver-im/beaver-server-social&type=Date)](https://star-history.com/#beaver-im/beaver-server-social&Date)
