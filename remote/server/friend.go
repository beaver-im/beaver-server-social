package server

import (
	"context"
	"net/http"

	"github.com/beaver-im/beaver-server-social/commonconfig"
	servertype "github.com/beaver-im/beaver-server-social/types/remote/server"
)

// GetFriendIds 查某用户的好友 ID 列表（Beaver 网关 /beaver/api/relation/friend/v1/ids）。
//
// 动态的可见范围是「好友圈」，发/看动态前先拿到好友集合做过滤，不在这里做分页。
func GetFriendIds(ctx context.Context, header http.Header, body *servertype.GetFriendIdsRequest) (*servertype.GetFriendIdsResponse, error) {
	return Post[servertype.GetFriendIdsResponse](ctx, commonconfig.BeaverRelationUrl+"/beaver/api/relation/friend/v1/ids", header, body)
}
