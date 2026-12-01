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

type CircleListPostsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 机器面：分页查询圈子帖子列表
func NewCircleListPostsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CircleListPostsLogic {
	return &CircleListPostsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("CircleListPosts", ctx),
	}
}

func (l *CircleListPostsLogic) CircleListPosts(req *types.MachineListPostsReq) (resp *types.MachineListPostsRes, err error) {
	db := l.svcCtx.DB.Model(&social_models.CirclePostModel{}).Where("circle_id = ?", req.CircleId)

	var total int64
	db.Count(&total)

	var posts []social_models.CirclePostModel
	db.Offset(int((req.Page - 1) * req.PageSize)).
		Limit(int(req.PageSize)).
		Order("created_at DESC").
		Find(&posts)

	// CommentCount / LikeCount 暂置 0（管理后台列表暂不需要，按需再加独立计数查询）。
	list := make([]types.MachinePostItem, 0, len(posts))
	for _, p := range posts {
		list = append(list, types.MachinePostItem{
			PostId:    p.PostID,
			CircleId:  p.CircleID,
			UserId:    p.UserID,
			Content:   p.Content,
			IsDeleted: p.IsDeleted,
			CreatedAt: p.CreatedAt.String(),
		})
	}

	return &types.MachineListPostsRes{Total: total, List: list}, nil
}
