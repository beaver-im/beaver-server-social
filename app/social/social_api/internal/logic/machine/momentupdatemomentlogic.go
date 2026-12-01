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

type MomentUpdateMomentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 机器面：更新动态（目前仅软删除标记）
func NewMomentUpdateMomentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MomentUpdateMomentLogic {
	return &MomentUpdateMomentLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("MomentUpdateMoment", ctx),
	}
}

func (l *MomentUpdateMomentLogic) MomentUpdateMoment(req *types.MachineUpdateMomentReq) (resp *types.MachineUpdateMomentRes, err error) {
	updates := map[string]interface{}{}
	if req.IsDeleted != nil {
		updates["is_deleted"] = *req.IsDeleted
	}
	if len(updates) > 0 {
		if err = l.svcCtx.MomentDB.Model(&social_models.MomentModel{}).Where("moment_id = ?", req.MomentId).Updates(updates).Error; err != nil {
			return nil, err
		}
	}

	return &types.MachineUpdateMomentRes{}, nil
}
