package server

import (
	"context"
	"net/http"

	servertype "github.com/beaver-im/beaver-server-social/types/remote/server"
)

// InitializeConversation 初始化会话。
func InitializeConversation(ctx context.Context, header http.Header, body *servertype.InitializeConversationReq) (*servertype.InitializeConversationRes, error) {
	return Post[servertype.InitializeConversationRes](ctx, "message", "/beaver/api/message/chat/v1/initialize_conversation", header, body)
}

// SendNotificationMessage 发会话内系统通知。
func SendNotificationMessage(ctx context.Context, header http.Header, body *servertype.SendNotificationMessageReq) (*servertype.SendNotificationMessageRes, error) {
	return Post[servertype.SendNotificationMessageRes](ctx, "message", "/beaver/api/message/chat/v1/send_notification_message", header, body)
}
