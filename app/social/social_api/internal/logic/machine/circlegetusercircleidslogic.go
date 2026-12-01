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

type CircleGetUserCircleIDsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 机器面：查询用户加入的圈子ID列表
func NewCircleGetUserCircleIDsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CircleGetUserCircleIDsLogic {
	return &CircleGetUserCircleIDsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("CircleGetUserCircleIDs", ctx),
	}
}

func (l *CircleGetUserCircleIDsLogic) CircleGetUserCircleIDs(req *types.MachineGetUserCircleIDsReq) (resp *types.MachineGetUserCircleIDsRes, err error) {
	var ids []string
	l.svcCtx.DB.Model(&social_models.CircleMemberModel{}).Where("user_id = ?", req.UserId).Pluck("circle_id", &ids)
	if ids == nil {
		ids = []string{}
	}

	return &types.MachineGetUserCircleIDsRes{CircleIds: ids}, nil
}
