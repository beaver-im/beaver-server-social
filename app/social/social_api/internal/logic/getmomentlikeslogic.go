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

type GetMomentLikesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 获取动态点赞列表的接口（分页）
func NewGetMomentLikesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMomentLikesLogic {
	return &GetMomentLikesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("GetMomentLikes", ctx),
	}
}

func (l *GetMomentLikesLogic) GetMomentLikes(req *types.GetMomentLikesReq) (resp *types.GetMomentLikesRes, err error) {
	// todo: add your logic here and delete this line

	return
}
