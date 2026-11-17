package server

import (
	"context"
	"net/http"

	"github.com/wsrh8888/beaver-server-social/commonconfig"
	servertype "github.com/wsrh8888/beaver-server-social/types/remote/server"
)

// InitializeConversation 初始化会话（Beaver 网关 /beaver/api/message/chat_s2s/v1/initialize_conversation）。
//
// 建圈、加圈后要有一个会话承载圈子消息；Beaver 网关按 conversation_id 幂等，重复调用不会建两个。
func InitializeConversation(ctx context.Context, header http.Header, body *servertype.InitializeConversationReq) (*servertype.InitializeConversationRes, error) {
	return Post[servertype.InitializeConversationRes](ctx, commonconfig.BeaverUrl+"/beaver/api/message/chat_s2s/v1/initialize_conversation", header, body)
}

// SendNotificationMessage 发会话内系统通知（Beaver 网关 /beaver/api/message/chat_s2s/v1/send_notification_message）。
func SendNotificationMessage(ctx context.Context, header http.Header, body *servertype.SendNotificationMessageReq) (*servertype.SendNotificationMessageRes, error) {
	return Post[servertype.SendNotificationMessageRes](ctx, commonconfig.BeaverUrl+"/beaver/api/message/chat_s2s/v1/send_notification_message", header, body)
}
