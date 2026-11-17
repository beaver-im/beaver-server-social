// Package server A 主体（beaver-server）核心能力的 S2S 出站契约。
//
// 团队之间不互通：本仓不 import 核心仓的任何 pb / 类型，跨团队调用只认 HTTP 上的 JSON。
// 因此这里按「本仓实际消费的字段」手写结构体，字段的 json tag 与核心仓 proto 生成的
// snake_case 标签逐字对齐（如 user_id_list / read_user_ids），多一个下划线就是 0 值。
//
// 只写本仓用到的字段：核心仓给多了不会错，少了才是契约变更，必须同步改这里。
package server

// UserInfo 用户基础信息（本仓只用到昵称/头像/状态等展示字段）。
type UserInfo struct {
	UserID    string `json:"userId,omitempty"`
	NickName  string `json:"nickName,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	Version   int64  `json:"version,omitempty"`
	Email     string `json:"email,omitempty"`
	Abstract  string `json:"abstract,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Status    int32  `json:"status,omitempty"`
	Source    int32  `json:"source,omitempty"`
	UserType  int32  `json:"userType,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// UserListInfoReq 批量查用户信息（Account.UserListInfo）。
type UserListInfoReq struct {
	UserIDList     []string `json:"userIdList,omitempty"`
	SinceTimestamp int64    `json:"sinceTimestamp,omitempty"`
}

// UserListInfoRes 用户信息表：user_id -> 信息。
type UserListInfoRes struct {
	UserInfo map[string]*UserInfo `json:"userInfo,omitempty"`
}

// InitializeConversationReq 初始化会话（Message.InitializeConversation）。
type InitializeConversationReq struct {
	ConversationID string   `json:"conversationId,omitempty"`
	Type           int32    `json:"type,omitempty"`
	UserIDs        []string `json:"userIds,omitempty"`
}

// InitializeConversationRes 返回会话 ID（幂等：已存在时回原 ID）。
type InitializeConversationRes struct {
	ConversationID string `json:"conversationId,omitempty"`
}

// SendNotificationMessageReq 会话内系统通知（建圈、加圈等）。
type SendNotificationMessageReq struct {
	ConversationID string   `json:"conversationId,omitempty"`
	MessageType    int32    `json:"messageType,omitempty"`
	Content        string   `json:"content,omitempty"`
	RelatedUserID  string   `json:"relatedUserId,omitempty"`
	ReadUserIDs    []string `json:"readUserIds,omitempty"`
}

// SendNotificationMessageRes 返回生成的消息 ID。
type SendNotificationMessageRes struct {
	MessageID string `json:"messageId,omitempty"`
}

// PushEventReq 投递通知事件（Notification.PushEvent）。
type PushEventReq struct {
	EventType   string   `json:"eventType,omitempty"`
	Category    string   `json:"category,omitempty"`
	FromUserID  string   `json:"fromUserId,omitempty"`
	TargetID    string   `json:"targetId,omitempty"`
	TargetType  string   `json:"targetType,omitempty"`
	PayloadJSON string   `json:"payloadJson,omitempty"`
	ToUserIDs   []string `json:"toUserIds,omitempty"`
	DedupHash   string   `json:"dedupHash,omitempty"`
}

// PushEventRes 返回事件 ID 与全局版本号。
type PushEventRes struct {
	EventID string `json:"eventId,omitempty"`
	Version int64  `json:"version,omitempty"`
}

// GetFriendIdsRequest 查某用户的好友 ID 列表（Friend.GetFriendIds）。
//
// 注意：核心仓 relation.proto 的字段名就是大驼峰 UserID，生成出来的 json tag 也是
// "UserID"，不是 user_id。这里照抄，改小写就对不上。
type GetFriendIdsRequest struct {
	UserID string `json:"UserID,omitempty"`
}

// GetFriendIdsResponse 好友 ID 列表。
type GetFriendIdsResponse struct {
	FriendIDs []string `json:"friendIds,omitempty"`
}
