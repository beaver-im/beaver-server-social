package server

import (
	"context"
	"net/http"

	servertype "github.com/beaver-im/beaver-server-social/types/remote/server"
)

// UserListInfo 批量查用户信息。
func UserListInfo(ctx context.Context, header http.Header, body *servertype.UserListInfoReq) (*servertype.UserListInfoRes, error) {
	return Post[servertype.UserListInfoRes](ctx, "account", "/beaver/api/account/user/v1/list_info", header, body)
}
