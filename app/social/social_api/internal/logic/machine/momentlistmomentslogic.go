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

type MomentListMomentsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 机器面：查询动态列表（不过滤软删除，由调用方按 isDeleted 判断）
func NewMomentListMomentsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MomentListMomentsLogic {
	return &MomentListMomentsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("MomentListMoments", ctx),
	}
}

func (l *MomentListMomentsLogic) MomentListMoments(req *types.MachineListMomentsReq) (resp *types.MachineListMomentsRes, err error) {
	db := l.svcCtx.MomentDB.Model(&social_models.MomentModel{})
	// 不带任何过滤条件时（管理后台全量列表）也不过滤软删除，由调用方按 is_deleted 字段自行筛选；
	// 指定 moment_id / user_id / keywords 时按条件过滤，仍包含软删除记录（管理后台要能看到）。
	if req.MomentId != "" {
		db = db.Where("moment_id = ?", req.MomentId)
	}
	if req.UserId != "" {
		db = db.Where("user_id = ?", req.UserId)
	}
	if req.Keywords != "" {
		db = db.Where("content LIKE ?", "%"+req.Keywords+"%")
	}

	var total int64
	db.Count(&total)

	var moments []social_models.MomentModel
	db.Order("created_at DESC").
		Offset(int((req.Page - 1) * req.PageSize)).
		Limit(int(req.PageSize)).
		Find(&moments)

	list := make([]types.MachineMomentItem, 0, len(moments))
	for _, m := range moments {
		files := make([]types.MachineMomentFileItem, 0)
		if m.Files != nil {
			for _, f := range *m.Files {
				files = append(files, types.MachineMomentFileItem{FileKey: f.FileKey})
			}
		}
		list = append(list, types.MachineMomentItem{
			MomentId:  m.MomentID,
			UserId:    m.UserID,
			Content:   m.Content,
			Files:     files,
			IsDeleted: m.IsDeleted,
			CreatedAt: m.CreatedAt.String(),
			UpdatedAt: m.UpdatedAt.String(),
		})
	}

	return &types.MachineListMomentsRes{Total: total, List: list}, nil
}
