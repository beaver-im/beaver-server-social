/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

package machine

import (
	"context"

	beaverlog "github.com/beaver-im/beaver-server-social/utils/beaverlog"
	"github.com/beaver-im/beaver-server-social/app/social/social_api/internal/svc"
	"github.com/beaver-im/beaver-server-social/app/social/social_api/internal/types"
	"github.com/beaver-im/beaver-server-social/app/social/social_models"
)

type MomentListMomentCommentsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 机器面：分页查询动态评论列表
func NewMomentListMomentCommentsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MomentListMomentCommentsLogic {
	return &MomentListMomentCommentsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("MomentListMomentComments", ctx),
	}
}

func (l *MomentListMomentCommentsLogic) MomentListMomentComments(req *types.MachineListMomentCommentsReq) (resp *types.MachineListMomentCommentsRes, err error) {
	db := l.svcCtx.MomentDB.Model(&social_models.MomentCommentModel{}).Where("moment_id = ?", req.MomentId)

	var total int64
	db.Count(&total)

	var comments []social_models.MomentCommentModel
	db.Offset(int((req.Page - 1) * req.PageSize)).
		Limit(int(req.PageSize)).
		Order("created_at DESC").
		Find(&comments)

	list := make([]types.MachineMomentCommentItem, 0, len(comments))
	for _, c := range comments {
		list = append(list, types.MachineMomentCommentItem{
			CommentId: c.CommentID,
			MomentId:  c.MomentID,
			UserId:    c.UserID,
			Content:   c.Content,
			CreatedAt: c.CreatedAt.String(),
			UpdatedAt: c.UpdatedAt.String(),
		})
	}

	return &types.MachineListMomentCommentsRes{Total: total, List: list}, nil
}
