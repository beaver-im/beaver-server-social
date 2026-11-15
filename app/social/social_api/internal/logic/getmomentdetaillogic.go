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

type GetMomentDetailLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 获取动态详情的接口（包含更多评论和点赞）
func NewGetMomentDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMomentDetailLogic {
	return &GetMomentDetailLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("GetMomentDetail", ctx),
	}
}

func (l *GetMomentDetailLogic) GetMomentDetail(req *types.GetMomentDetailReq) (resp *types.GetMomentDetailRes, err error) {
	// todo: add your logic here and delete this line

	return
}
