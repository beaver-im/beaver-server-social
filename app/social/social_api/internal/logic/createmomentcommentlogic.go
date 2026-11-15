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

type CreateMomentCommentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 发表评论的接口
func NewCreateMomentCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateMomentCommentLogic {
	return &CreateMomentCommentLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("CreateMomentComment", ctx),
	}
}

func (l *CreateMomentCommentLogic) CreateMomentComment(req *types.CreateMomentCommentReq) (resp *types.CreateMomentCommentRes, err error) {
	// todo: add your logic here and delete this line

	return
}
