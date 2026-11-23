// Package server 收费模块圈子/动态服务 → Beaver（RemoteProxy.Beaver：A 主体整体，唯一入口 gateway_api）的 S2S 出站客户端。
//
// 团队之间不互通：本仓不直连 Beaver 内部的 etcd、不 import 它的 pb，统一走
// RemoteProxy.Beaver 登记的 gateway_api 六段 /beaver/api/{service}/machine/v1/{action} 契约（client_credentials 换票 + Bearer），不经过任何编排门面。
//
// 结构对齐 beaver-server/remote/<模块>：
//   - enter.go  装配凭据（Init），持有本包唯一的 Client（token 缓存挂在这里）
//   - remote.go 持有秘钥签发与发包的 plumbing（Post / Get / Delete）
//   - token.go  auth 秘钥签发（POST /beaver/api/account/auth_public/v1/issue，经网关转 account）
//   - user.go / chat.go / friend.go / notification.go  按 Beaver 业务模块分组的业务方法
//
// 契约在 types/remote/server：本仓按实际消费的字段自持，不引用 Beaver 内部类型。
package server

import (
	"sync"
	"time"
)

// client 本包唯一的出站客户端，Init 时装配。
var client *Client

// Init 装配出站凭据（RemoteProxy.Beaver 里本团队的一套 client_credentials）。
// 只在该服务装配依赖时调用一次；对端域名由 commonconfig.Load 从 RemoteProxy.Beaver 灌进 BeaverUrl。
func Init(clientID, clientSecret string) {
	client = &Client{clientID: clientID, clientSecret: clientSecret}
}

// Client 持凭据与换来的票，换票缓存挂在它上面。
//
// 业务方法一律是包级函数（对齐 beaver-server/remote 范式），本类型只负责「用谁的票」，
// 不对外暴露任何 Method —— svc 里不该出现它。
type Client struct {
	clientID     string
	clientSecret string

	mu        sync.Mutex
	bearer    string
	expiresAt time.Time
}
