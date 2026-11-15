package handler

import (
	"beaver/common/response"
	"github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/logic"
	"github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/svc"
	"github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/types"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func CreateMomentCommentHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateMomentCommentReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := logic.NewCreateMomentCommentLogic(r.Context(), svcCtx)
		resp, err := l.CreateMomentComment(&req)
		response.Response(r, w, resp, err)
	}
}
