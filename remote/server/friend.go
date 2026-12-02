package server

import (
	"context"
	"net/http"

	servertype "github.com/beaver-im/beaver-server-social/types/remote/server"
)

// GetFriendIds 查某用户的好友 ID 列表。
func GetFriendIds(ctx context.Context, header http.Header, body *servertype.GetFriendIdsRequest) (*servertype.GetFriendIdsResponse, error) {
	return Post[servertype.GetFriendIdsResponse](ctx, "relation", "/beaver/api/relation/friend/v1/ids", header, body)
}
