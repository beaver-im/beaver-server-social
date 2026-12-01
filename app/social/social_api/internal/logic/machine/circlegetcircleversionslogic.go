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

type CircleGetCircleVersionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 机器面：按版本号增量返回用户圈子的变更
func NewCircleGetCircleVersionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CircleGetCircleVersionsLogic {
	return &CircleGetCircleVersionsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("CircleGetCircleVersions", ctx),
	}
}

func (l *CircleGetCircleVersionsLogic) CircleGetCircleVersions(req *types.MachineGetCircleVersionsReq) (resp *types.MachineGetCircleVersionsRes, err error) {
	var members []social_models.CircleMemberModel
	l.svcCtx.DB.Where("user_id = ?", req.UserId).Find(&members)
	if len(members) == 0 {
		return &types.MachineGetCircleVersionsRes{List: []types.MachineCircleVersionItem{}}, nil
	}

	circleIDs := make([]string, 0, len(members))
	roleMap := make(map[string]int64, len(members))
	for _, m := range members {
		circleIDs = append(circleIDs, m.CircleID)
		roleMap[m.CircleID] = int64(m.Role)
	}

	var circles []social_models.CircleModel
	l.svcCtx.DB.Where("circle_id IN ? AND version > ?", circleIDs, req.Version).Find(&circles)

	ids := make([]string, 0, len(circles))
	for _, c := range circles {
		ids = append(ids, c.CircleID)
	}
	memberCountMap := countMembersByCircleIDs(l.svcCtx, ids)

	list := make([]types.MachineCircleVersionItem, 0, len(circles))
	for _, c := range circles {
		role := roleMap[c.CircleID]
		if c.IsDeleted {
			role = 0
		}
		list = append(list, types.MachineCircleVersionItem{
			CircleId:    c.CircleID,
			Name:        c.Name,
			Avatar:      c.Avatar,
			MemberCount: memberCountMap[c.CircleID],
			Role:        role,
			Version:     c.Version,
		})
	}

	return &types.MachineGetCircleVersionsRes{List: list}, nil
}
