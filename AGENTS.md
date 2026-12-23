# Beaver Server Social：协作者入口

主手册：[docs/README.md](docs/README.md)。本文件只保留硬约束和任务导航。

## 项目边界

- 本仓是 Go / go-zero 社交独立仓，模块名 `github.com/beaver-im/beaver-server-social`；唯一业务进程为 `app/social/social_api`。
- `.api` 是 HTTP 契约事实源。先改 `app/social/social_api/api/*.api`，用本仓 `template/` 生成，再写 logic；不手写等价 handler/routes/types。
- 一个进程承载圈子与动态，共用一个 `beaver_social` 库：`DB` → `beaver_social`。
- 保护面使用 `JwtS2s`，受众 `social:internal`；`machine/v1/token` 以 clientId/clientSecret 换 Bearer，不挂验票中间件。
- 不持有他服务 DSN、不引用他仓 model；社交内部只有一个连接，新增 model 用 `circle_*` / `moment_*` 前缀区分归属。
- A 主体能力统一经 `RemoteProxy.Beaver` 的 gateway_api；VersionGen 与 RocketMQ 属于 circle 模块。

## 执行边界

- `S2S.Secret`、`S2S.Clients` 构造期缺失会 panic；`RemoteProxy.Beaver.Services` 解析后地址缺一也 panic。
- 根 `main.go -db` 使用源码内本地 DSN，负责 `beaver_social` 的建库与 AutoMigrate；业务启动不迁移。
- 修改前检查暂存、未暂存和未跟踪差异；不覆盖他人工作，不擅自暂存、提交、推送、还原。
- 不读取或输出真实密钥、Token、DSN 或用户隐私；部署、迁移、启动、压测另行授权。
- Go 文件保留完整双语版权头（`SPDX-License-Identifier: Apache-2.0`）；日志 `text` 用中文，结构化数据放 `data`。

## 任务入口

| 任务 | 先读 |
|---|---|
| 进程、单库与团队边界 | [第 1 章](docs/01-architecture/README.md) |
| 目录、生成与改动落点 | [第 2 章](docs/02-layout/README.md) |
| 契约、换票与跨仓调用 | [第 3 章](docs/03-contracts/README.md) |
| 圈子/动态模型、迁移与一致性 | [第 4 章](docs/04-data/README.md) |
| 配置、构建、验证与诊断 | [第 5 章](docs/05-build/README.md) |
| 决策与文档维护 | [第 6 章](docs/06-decisions/README.md) |

文档校验：`node scripts/check-knowledge.mjs`；只检查登记、链接、章节和路径。
