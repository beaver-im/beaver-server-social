package server

import (
	"context"
	"net/http"

	"github.com/beaver-im/beaver-server-social/commonconfig"
	servertype "github.com/beaver-im/beaver-server-social/types/remote/server"
)

// UserListInfo 批量查用户信息（Beaver 网关 /beaver/api/account/user/v1/list_info）。
//
// 圈子/动态的帖子、评论、点赞都要展示作者昵称头像，统一走这一个批量接口，不逐个查。
func UserListInfo(ctx context.Context, header http.Header, body *servertype.UserListInfoReq) (*servertype.UserListInfoRes, error) {
	return Post[servertype.UserListInfoRes](ctx, commonconfig.BeaverAccountUrl+"/beaver/api/account/user/v1/list_info", header, body)
}
