# 🤝 Contributing to Beaver Server Social

Thank you for your interest in contributing to **beaver-server-social**! This guide covers repository setup, engineering conventions, and the pull request workflow.

## 📋 Table of Contents

- [Code of Conduct](#code-of-conduct)
- [How Can I Contribute?](#how-can-i-contribute)
- [Development Setup](#development-setup)
- [Coding Standards](#coding-standards)
- [Commit Guidelines](#commit-guidelines)
- [Pull Request Process](#pull-request-process)
- [Getting Help](#getting-help)

## 📜 Code of Conduct

By participating in this project, you agree to uphold a respectful, collaborative, constructive, and professional community environment.

## 🎯 How Can I Contribute?

### 🐛 Reporting Bugs

Check existing issues first to avoid duplicates, then open an issue with reproduction steps, expected vs. actual behavior, Go/MySQL/Redis/MQ environment details, and redacted logs.

### 💡 Suggesting Enhancements

Open an issue describing the problem statement, proposed solution, and impact on `app/social/social_api/api/*.api` contracts or the `beaver_social` schema.

### 🔧 Code Contributions

1. **Fork** `https://github.com/beaver-im/beaver-server-social`
2. **Create** a feature branch (`git checkout -b feature/your-feature`)
3. **Implement** and verify your changes
4. **Submit** a pull request

## 🛠️ Development Setup

### Prerequisites

- Go >= 1.26 (pinned in [go.mod](go.mod): `1.26.8`)
- `goctl` (matching go-zero `v1.7.4`)
- MySQL >= 8.0 (`beaver_social`)
- Redis >= 6.0
- ETCD >= 3.5
- RocketMQ (for circle sync/event delivery)

### Local Development

```bash
# 1. Clone your fork
git clone https://github.com/YOUR_USERNAME/beaver-server-social.git
cd beaver-server-social

# 2. Add upstream remote
git remote add upstream https://github.com/beaver-im/beaver-server-social.git

# 3. Install dependencies
go mod tidy

# 4. Initialize the beaver_social database and tables
go run main.go -db

# 5. Build & test
go build ./...
go test ./...
```

## 📝 Coding Standards

- **Go Style**: Follow [Effective Go](https://golang.org/doc/effective_go.html), format with `gofmt`, and check with `go vet ./...`.
- **Contract-First**: `.api` files under `app/social/social_api/api/` are the source of truth. Regenerate handler/routes/types using `--home ../../../template` instead of hand-editing generated files:
  ```bash
  cd app/social/social_api
  goctl api go -api social_api.api -dir . --home ../../../template
  ```
- **Copyright Header**: Keep the Apache-2.0 license header (`SPDX-License-Identifier: Apache-2.0`) on Go source files.
- **Single DB**: `DB` connects to `beaver_social`; circle and moment tables share one connection and are distinguished by `circle_*` / `moment_*` prefixes. Outbound calls to core IM go through the `remote/<service>/` packages (`account` / `relation` / `message` / `notification`) over S2S HTTP.
- **Logging**: Use `utils/beaverlog` (`logger.Info / Warn / Error(model.LogMsg{Text, Data})`), with Chinese `text` and structured `data`. Never log tokens or DSNs.
- **Handbook Check**: Run `node scripts/check-knowledge.mjs` whenever modifying `docs/` or `AGENTS.md`.

For full engineering rules, see [AGENTS.md](AGENTS.md) and [docs/README.md](docs/README.md).

## 📝 Commit Guidelines

We follow [Conventional Commits](https://www.conventionalcommits.org/):

```text
<type>[optional scope]: <description>
```

Common types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `chore`.

## 🔄 Pull Request Process

1. Rebase onto `upstream/main`:
   ```bash
   git fetch upstream
   git rebase upstream/main
   ```
2. Run checks:
   ```bash
   gofmt -s -w .
   go vet ./...
   go test ./...
   node scripts/check-knowledge.mjs
   ```
3. Update `.api` definitions, generated code, `README.md`, and `docs/` in the same PR when contracts or boundaries change.

## 🆘 Getting Help

- **Issues**: [GitHub Issues](https://github.com/beaver-im/beaver-server-social/issues)
- **Email**: [751135385@qq.com](mailto:751135385@qq.com)
- **QQ Group**: [1013328597](https://qm.qq.com/q/82rbf7QBzO)
