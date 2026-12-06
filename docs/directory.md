# 工程目录

路径均相对仓根。

| 路径 | 职责 | 修改提示 |
|---|---|---|
| `main.go` | `-db` 初始化入口 | 建 `beaver_social` 并迁移；不是业务进程 |
| `app/social/social_api/social_api.api` | HTTP 契约总入口 | 根集中 import，子文件不互相 import |
| `app/social/social_api/api/` | circle/moment/post/comment/machine 契约 | 先改契约再生成 |
| `app/social/social_api/social.go` | 唯一业务进程 | REST、ETCD，不执行迁移 |
| `app/social/social_api/internal/handler/` | 生成接入层 | 不手写等价实现 |
| `app/social/social_api/internal/logic/` | 圈子与动态业务 | 普通扩展点 |
| `app/social/social_api/internal/types/` | 生成请求/响应 | 由契约生成 |
| `app/social/social_api/internal/middleware/` | `JwtS2s` | 受众 `social:internal` |
| `app/social/social_api/internal/svc/servicecontext.go` | 单库连接、Redis、MQ、VersionGen、remote | 唯一 DB 装配点 |
| `app/social/social_api/etc/social.yaml` | 本地配置 | 含一个 Mysql DataSource（`beaver_social`） |
| `app/social/social_models/` | 圈子与动态模型 | 按 `circle_*` / `moment_*` 前缀区分归属 |
| `remote/<服务短名>/`、`types/remote/<服务短名>/` | A 主体 S2S 出站（account / relation / message / notification） | 不引用他仓 model |
| `commonconfig/` | 出站注册表 | Beaver 为 gateway 唯一入口 |
| `core/version/` | circle 增量版本生成 | 绑定 Redis 与同一个 `DB` |
| `template/` | goctl 模板 | 从服务目录用 `../../../template` |
| `deploy/docker/` | Dockerfile、根 compose、按域 yaml、config 规则与 start/stop/update | 环境操作需授权 |
| `deploy/k8s/` | Kubernetes 清单（namespace / ConfigMap / Secret / Deployment+Service） | 草稿态，apply 前需渲染占位符 |
| `scripts/check-knowledge.mjs` | 文档只读校验 | 不编译、不测试 |
| `docs/` | 工程手册与 ADR | 不放需求与流水账 |

## 快速定位

- 加圈子接口：`api/circle.api` → 总入口 → 生成物 → logic → circle 模型。
- 加动态接口：`api/moment.api`、`post.api`、`comment.api` → 同一个 `DB`。
- 加机器能力：对应业务 `.api` + `machine.api`，检查 `S2S.Clients`。
- 查启动失败：`social.go` → `config.Config` → `NewServiceContext` → `deploy/docker/social/`。
