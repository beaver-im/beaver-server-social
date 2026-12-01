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

type CircleGetCircleMembersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 机器面：分页查询圈子成员
func NewCircleGetCircleMembersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CircleGetCircleMembersLogic {
	return &CircleGetCircleMembersLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("CircleGetCircleMembers", ctx),
	}
}

func (l *CircleGetCircleMembersLogic) CircleGetCircleMembers(req *types.MachineGetCircleMembersReq) (resp *types.MachineGetCircleMembersRes, err error) {
	var total int64
	l.svcCtx.DB.Model(&social_models.CircleMemberModel{}).Where("circle_id = ?", req.CircleId).Count(&total)

	var members []social_models.CircleMemberModel
	l.svcCtx.DB.Where("circle_id = ?", req.CircleId).
		Offset(int((req.Page - 1) * req.PageSize)).
		Limit(int(req.PageSize)).
		Find(&members)

	list := make([]types.MachineCircleMemberItem, 0, len(members))
	for _, m := range members {
		list = append(list, types.MachineCircleMemberItem{
			CircleId: m.CircleID,
			UserId:   m.UserID,
			Role:     int64(m.Role),
		})
	}

	return &types.MachineGetCircleMembersRes{Total: total, List: list}, nil
}
