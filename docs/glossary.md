# 术语表

| 术语 | 本仓含义 |
|---|---|
| social_api | 唯一业务进程，同时承载 circle 与 moment |
| circle | 圈子域；使用 `DB` 与 `beaver_circle` |
| moment | 动态域；使用 `MomentDB` 与 `beaver_moment` |
| feed | 动态列表 group |
| JwtS2s | 受众 `social:internal` 的机器票验签中间件 |
| machine token | clientId/clientSecret 换 Bearer 的公开换票端点 |
| VersionGen | circle 增量同步版本生成器，绑定 Redis 与 circle DB |
| RemoteProxy | A 主体出站地址与凭据注册表 |
| parentId | 动态评论指向顶层评论的字段 |
| replyToCommentId | 动态评论指向具体被回复评论的字段 |
| 两层评论 | 只允许顶层评论及其回复，不产生第三层 |
