package logic

import (
	"context"

	"github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/svc"
	"github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type GetMomentCommentsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 获取动态评论列表的接口（分页）
func NewGetMomentCommentsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMomentCommentsLogic {
	return &GetMomentCommentsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("GetMomentComments", ctx),
	}
}

func (l *GetMomentCommentsLogic) GetMomentComments(req *types.GetMomentCommentsReq) (resp *types.GetMomentCommentsRes, err error) {
	// todo: add your logic here and delete this line

	return
}
