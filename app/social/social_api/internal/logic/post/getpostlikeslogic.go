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

package post

import (
	"context"

	beaverlog "github.com/beaver-im/beaver-server-social/utils/beaverlog"
	"github.com/beaver-im/beaver-server-social/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-social/app/social/social_api/internal/svc"
	"github.com/beaver-im/beaver-server-social/app/social/social_api/internal/types"
	"github.com/beaver-im/beaver-server-social/app/social/social_models"
	server "github.com/beaver-im/beaver-server-social/remote/server"
	servertype "github.com/beaver-im/beaver-server-social/types/remote/server"
)

type GetPostLikesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewGetPostLikesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPostLikesLogic {
	return &GetPostLikesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("get_post_likes", ctx),
	}
}

func (l *GetPostLikesLogic) GetPostLikes(req *types.GetPostLikesReq) (resp *types.GetPostLikesRes, err error) {
	page := req.Page
	limit := req.Limit
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 50
	}
	offset := (page - 1) * limit

	var totalCount int64
	if err = l.svcCtx.DB.Model(&social_models.CircleLikeModel{}).
		Where("post_id = ?", req.PostID).
		Count(&totalCount).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "统计帖子点赞失败", Data: map[string]any{"postId": req.PostID, "err": err.Error()}})
		return nil, err
	}

	var likes []social_models.CircleLikeModel
	if err = l.svcCtx.DB.Where("post_id = ?", req.PostID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&likes).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "查询帖子点赞列表失败", Data: map[string]any{"postId": req.PostID, "err": err.Error()}})
		return nil, err
	}

	userIds := make([]string, 0, len(likes))
	for _, like := range likes {
		userIds = append(userIds, like.UserID)
	}

	userInfoMap := make(map[string]*servertype.UserInfo)
	if len(userIds) > 0 {
		userResp, rpcErr := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{
			UserIDList: userIds,
		})
		if rpcErr == nil && userResp != nil {
			userInfoMap = userResp.UserInfo
		}
	}

	likeInfos := make([]types.GetPostLikesInfo, 0, len(likes))
	for _, like := range likes {
		userName, avatar := "", ""
		if info := userInfoMap[like.UserID]; info != nil {
			userName = info.NickName
			avatar = info.Avatar
		}
		likeInfos = append(likeInfos, types.GetPostLikesInfo{
			UserID:    like.UserID,
			UserName:  userName,
			Avatar:    avatar,
			CreatedAt: like.CreatedAt.String(),
		})
	}

	return &types.GetPostLikesRes{
		Count: totalCount,
		List:  likeInfos,
	}, nil
}
