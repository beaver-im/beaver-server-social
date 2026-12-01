package server

import (
	"context"
	"net/http"

	"github.com/beaver-im/beaver-server-social/commonconfig"
	servertype "github.com/beaver-im/beaver-server-social/types/remote/server"
)

// PushEvent 投递通知事件（Beaver 网关 /beaver/api/notification/push/v1/push_event）。
//
// 动态被评论/点赞时投一条事件，由 Beaver 网关负责去重、合并与推送到端；本仓不做重试。
func PushEvent(ctx context.Context, header http.Header, body *servertype.PushEventReq) (*servertype.PushEventRes, error) {
	return Post[servertype.PushEventRes](ctx, commonconfig.BeaverNotificationUrl+"/beaver/api/notification/push/v1/push_event", header, body)
}
