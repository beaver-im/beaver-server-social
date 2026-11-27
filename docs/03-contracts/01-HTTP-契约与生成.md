# 3.1 HTTP 契约与生成

[返回本章](README.md) · [全书目录](../README.md)

`social_api.api` 在根集中 import：

```text
circle.api
moment.api
post.api
comment.api
machine.api
```

子文件之间不互相 import，不照搬 call 的单链方案。在 `app/social/social_api/` 执行：

```sh
goctl api go -api social_api.api -dir . --home ../../../template
```

先改 `.api` 再生成 handler/routes/types；生成物不手改。

## 路由面

外部前缀：

```text
/beaver-social/api/social/<group>/v1/<action>
```

业务 group 包括 `circle`、`feed`、`comment`、`like`、`post` 和机器业务 group（`machine` 只放换票端点，圈子/动态的机器接口同在 `machine` group，靠动作名区分）。保护面由各 service 的 `JwtS2s` 声明；新增 group 需同步总入口、生成物、网关闭环与调用方。

同名动作按域加前缀避免冲突：动态评论用 `comment/v1/moment_create`、`comment/v1/moment_list`（圈子帖子评论保留 `create`/`list`）；机器面列表用 `machine/v1/list_circle_comments`、`machine/v1/list_moment_comments`。

## 契约规则

- Req/Res 每接口独立，不在万能结构里塞 circle/moment 全部字段。
- 列表明确分页、筛选、排序与批量 enrich 语义，避免 N+1 查询。
- 评论请求必须明确所属域、父评论和被回复评论，服务端重新校验两层结构。
- 写接口明确幂等、权限与状态错误；HTTP 成功不替代后续事件确认。

[返回本章](README.md) · [全书目录](../README.md)
