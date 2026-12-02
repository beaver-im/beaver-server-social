package server

import (
	"context"
	"net/http"

	servertype "github.com/beaver-im/beaver-server-social/types/remote/server"
)

// PushEvent 投递通知事件。
func PushEvent(ctx context.Context, header http.Header, body *servertype.PushEventReq) (*servertype.PushEventRes, error) {
	return Post[servertype.PushEventRes](ctx, "notification", "/beaver/api/notification/push/v1/push_event", header, body)
}
