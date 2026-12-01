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

type CircleGetCircleListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 机器面：查询圈子列表（含软删除标记，可按用户/关键词/圈子ID过滤）
func NewCircleGetCircleListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CircleGetCircleListLogic {
	return &CircleGetCircleListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("CircleGetCircleList", ctx),
	}
}

func (l *CircleGetCircleListLogic) CircleGetCircleList(req *types.MachineGetCircleListReq) (resp *types.MachineGetCircleListRes, err error) {
	db := l.svcCtx.DB.Model(&social_models.CircleModel{}).Where("is_deleted = ?", false)
	if req.CircleId != "" {
		db = db.Where("circle_id = ?", req.CircleId)
	}
	if req.UserId != "" {
		var ids []string
		l.svcCtx.DB.Model(&social_models.CircleMemberModel{}).Where("user_id = ?", req.UserId).Pluck("circle_id", &ids)
		db = db.Where("circle_id IN ?", ids)
	}
	if req.Keywords != "" {
		db = db.Where("name LIKE ? OR description LIKE ?", "%"+req.Keywords+"%", "%"+req.Keywords+"%")
	}

	var total int64
	db.Count(&total)

	var circles []social_models.CircleModel
	db.Order("created_at DESC").
		Offset(int((req.Page - 1) * req.PageSize)).
		Limit(int(req.PageSize)).
		Find(&circles)

	circleIDs := make([]string, 0, len(circles))
	for _, c := range circles {
		circleIDs = append(circleIDs, c.CircleID)
	}
	memberCountMap := countMembersByCircleIDs(l.svcCtx, circleIDs)
	postCountMap := countPostsByCircleIDs(l.svcCtx, circleIDs)

	list := make([]types.MachineCircleItem, 0, len(circles))
	for _, c := range circles {
		list = append(list, types.MachineCircleItem{
			CircleId:    c.CircleID,
			Name:        c.Name,
			Description: c.Description,
			Avatar:      c.Avatar,
			CreatorId:   c.CreatorID,
			JoinType:    int64(c.JoinType),
			MemberCount: memberCountMap[c.CircleID],
			PostCount:   postCountMap[c.CircleID],
			IsDeleted:   c.IsDeleted,
			CreatedAt:   c.CreatedAt.String(),
			UpdatedAt:   c.UpdatedAt.String(),
		})
	}

	return &types.MachineGetCircleListRes{Total: total, List: list}, nil
}

// countMembersByCircleIDs 批量统计各圈子的成员数（用于列表展示）。
func countMembersByCircleIDs(svcCtx *svc.ServiceContext, circleIDs []string) map[string]int64 {
	m := make(map[string]int64)
	if len(circleIDs) == 0 {
		return m
	}
	var rows []struct {
		CircleId string
		Cnt      int64
	}
	svcCtx.DB.Model(&social_models.CircleMemberModel{}).
		Select("circle_id, COUNT(*) as cnt").
		Where("circle_id IN ?", circleIDs).
		Group("circle_id").
		Scan(&rows)
	for _, row := range rows {
		m[row.CircleId] = row.Cnt
	}
	return m
}

// countPostsByCircleIDs 批量统计各圈子的帖子数（未删除）。
func countPostsByCircleIDs(svcCtx *svc.ServiceContext, circleIDs []string) map[string]int64 {
	m := make(map[string]int64)
	if len(circleIDs) == 0 {
		return m
	}
	var rows []struct {
		CircleId string
		Cnt      int64
	}
	svcCtx.DB.Model(&social_models.CirclePostModel{}).
		Select("circle_id, COUNT(*) as cnt").
		Where("circle_id IN ? AND is_deleted = ?", circleIDs, false).
		Group("circle_id").
		Scan(&rows)
	for _, row := range rows {
		m[row.CircleId] = row.Cnt
	}
	return m
}
