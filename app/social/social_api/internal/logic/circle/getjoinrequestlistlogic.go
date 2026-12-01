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

package circle

import (
	"context"
	"fmt"

	beaverlog "github.com/beaver-im/beaver-server-social/utils/beaverlog"

	"github.com/beaver-im/beaver-server-social/app/social/social_api/internal/svc"
	"github.com/beaver-im/beaver-server-social/app/social/social_api/internal/types"
	"github.com/beaver-im/beaver-server-social/app/social/social_models"
	server "github.com/beaver-im/beaver-server-social/remote/server"
	servertype "github.com/beaver-im/beaver-server-social/types/remote/server"
)

type GetJoinRequestListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewGetJoinRequestListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetJoinRequestListLogic {
	return &GetJoinRequestListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("get_join_request_list", ctx),
	}
}

func (l *GetJoinRequestListLogic) GetJoinRequestList(req *types.GetJoinRequestListReq) (resp *types.GetJoinRequestListRes, err error) {
	// 权限校验
	var operator social_models.CircleMemberModel
	if err = l.svcCtx.DB.Where("circle_id = ? AND user_id = ?", req.CircleID, req.UserID).First(&operator).Error; err != nil {
		return nil, fmt.Errorf("无权限")
	}
	if operator.Role > 2 {
		return nil, fmt.Errorf("仅圈主和管理员可查看申请列表")
	}

	var total int64
	var list []social_models.CircleJoinRequestModel
	l.svcCtx.DB.Model(&social_models.CircleJoinRequestModel{}).
		Where("circle_id = ? AND status = 0", req.CircleID).
		Count(&total)
	l.svcCtx.DB.Where("circle_id = ? AND status = 0", req.CircleID).
		Order("created_at DESC").
		Offset((req.Page - 1) * req.Limit).
		Limit(req.Limit).
		Find(&list)

	if len(list) == 0 {
		return &types.GetJoinRequestListRes{Count: total, List: []types.GetJoinRequestListItem{}}, nil
	}

	// 批量拉取用户信息
	userIDs := make([]string, 0, len(list))
	for _, r := range list {
		userIDs = append(userIDs, r.UserID)
	}
	userResp, _ := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIDList: userIDs})

	items := make([]types.GetJoinRequestListItem, 0, len(list))
	for _, r := range list {
		item := types.GetJoinRequestListItem{
			RequestID: fmt.Sprintf("%d", r.ID),
			UserID:    r.UserID,
			Reason:    r.Reason,
			CreatedAt: r.CreatedAt.String(),
		}
		if userResp != nil {
			if info := userResp.UserInfo[r.UserID]; info != nil {
				item.UserName = info.NickName
				item.Avatar = info.Avatar
			}
		}
		items = append(items, item)
	}

	return &types.GetJoinRequestListRes{Count: total, List: items}, nil
}
