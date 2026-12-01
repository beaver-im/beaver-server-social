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
	"time"

	beaverlog "github.com/beaver-im/beaver-server-social/utils/beaverlog"

	"github.com/beaver-im/beaver-server-social/app/social/social_api/internal/svc"
	"github.com/beaver-im/beaver-server-social/app/social/social_api/internal/types"
	"github.com/beaver-im/beaver-server-social/app/social/social_models"
)

type ResolveCircleInviteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewResolveCircleInviteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResolveCircleInviteLogic {
	return &ResolveCircleInviteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("resolve_circle_invite", ctx),
	}
}

func (l *ResolveCircleInviteLogic) ResolveCircleInvite(req *types.ResolveCircleInviteReq) (resp *types.ResolveCircleInviteRes, err error) {
	resp = &types.ResolveCircleInviteRes{Code: req.Code, Valid: false}
	if req.Code == "" {
		return resp, nil
	}

	var invite social_models.CircleInviteModel
	if e := l.svcCtx.DB.Where("token = ?", req.Code).First(&invite).Error; e != nil {
		return resp, nil
	}
	if invite.Status == 2 || invite.Status == 3 {
		return resp, nil
	}
	if invite.MaxUses > 0 && invite.UsedCount >= invite.MaxUses {
		return resp, nil
	}
	if invite.ExpireAt > 0 && time.Now().Unix() >= invite.ExpireAt {
		return resp, nil
	}

	var circle social_models.CircleModel
	if e := l.svcCtx.DB.Where("circle_id = ? AND is_deleted = false", invite.CircleID).First(&circle).Error; e != nil {
		return resp, nil
	}

	alreadyJoined := false
	var member social_models.CircleMemberModel
	if l.svcCtx.DB.Where("circle_id = ? AND user_id = ?", invite.CircleID, req.UserID).First(&member).Error == nil {
		alreadyJoined = true
	}

	resp.Valid = true
	resp.CircleID = circle.CircleID
	resp.Name = circle.Name
	resp.Avatar = circle.Avatar
	resp.Description = circle.Description
	resp.MemberCount = countMembers(l.svcCtx.DB, circle.CircleID)
	resp.JoinType = circle.JoinType
	resp.AlreadyJoined = alreadyJoined
	return resp, nil
}
