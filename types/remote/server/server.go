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
	UserId    string `json:"user_id,omitempty"`
	NickName  string `json:"nick_name,omitempty"`
	Avatar    string `json:"avatar,omitempty"`
	Version   int64  `json:"version,omitempty"`
	Email     string `json:"email,omitempty"`
	Abstract  string `json:"abstract,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Status    int32  `json:"status,omitempty"`
	Source    int32  `json:"source,omitempty"`
	UserType  int32  `json:"user_type,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

// UserListInfoReq 批量查用户信息（Account.UserListInfo）。
type UserListInfoReq struct {
	UserIdList     []string `json:"user_id_list,omitempty"`
	SinceTimestamp int64    `json:"since_timestamp,omitempty"`
}

// UserListInfoRes 用户信息表：user_id -> 信息。
type UserListInfoRes struct {
	UserInfo map[string]*UserInfo `json:"user_info,omitempty"`
}

// InitializeConversationReq 初始化会话（Message.InitializeConversation）。
type InitializeConversationReq struct {
	ConversationId string   `json:"conversation_id,omitempty"`
	Type           int32    `json:"type,omitempty"`
	UserIds        []string `json:"user_ids,omitempty"`
}

// InitializeConversationRes 返回会话 ID（幂等：已存在时回原 ID）。
type InitializeConversationRes struct {
	ConversationId string `json:"conversation_id,omitempty"`
}

// SendNotificationMessageReq 会话内系统通知（建圈、加圈等）。
type SendNotificationMessageReq struct {
	ConversationId string   `json:"conversation_id,omitempty"`
	MessageType    int32    `json:"message_type,omitempty"`
	Content        string   `json:"content,omitempty"`
	RelatedUserId  string   `json:"related_user_id,omitempty"`
	ReadUserIds    []string `json:"read_user_ids,omitempty"`
}

// SendNotificationMessageRes 返回生成的消息 ID。
type SendNotificationMessageRes struct {
	MessageId string `json:"message_id,omitempty"`
}

// PushEventReq 投递通知事件（Notification.PushEvent）。
type PushEventReq struct {
	EventType   string   `json:"event_type,omitempty"`
	Category    string   `json:"category,omitempty"`
	FromUserId  string   `json:"from_user_id,omitempty"`
	TargetId    string   `json:"target_id,omitempty"`
	TargetType  string   `json:"target_type,omitempty"`
	PayloadJson string   `json:"payload_json,omitempty"`
	ToUserIds   []string `json:"to_user_ids,omitempty"`
	DedupHash   string   `json:"dedup_hash,omitempty"`
}

// PushEventRes 返回事件 ID 与全局版本号。
type PushEventRes struct {
	EventId string `json:"event_id,omitempty"`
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
	FriendIds []string `json:"friend_ids,omitempty"`
}
