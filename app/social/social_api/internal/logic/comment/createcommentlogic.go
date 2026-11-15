/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/wsrh8888/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

package comment

import (
	"beaver/common/identity"
	"context"
	"fmt"

	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/svc"
	"github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/types"
	"github.com/wsrh8888/beaver-server-social/app/social/social_models"
	server "github.com/wsrh8888/beaver-server-social/remote/server"
	servertype "github.com/wsrh8888/beaver-server-social/types/remote/server"

	"github.com/google/uuid"
)

type CreateCommentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewCreateCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCommentLogic {
	return &CreateCommentLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("create_comment", ctx),
	}
}

func (l *CreateCommentLogic) CreateComment(req *types.CreateCommentReq) (resp *types.CreateCommentRes, err error) {
	var p social_models.CirclePostModel
	if err = l.svcCtx.DB.Where("post_id = ? AND is_deleted = false", req.PostID).First(&p).Error; err != nil {
		return nil, fmt.Errorf("帖子不存在")
	}

	// 查被回复用户ID
	replyToUserID := ""
	if req.ReplyToCommentID != "" {
		var replyTo social_models.CircleCommentModel
		if l.svcCtx.DB.Where("comment_id = ?", req.ReplyToCommentID).First(&replyTo).Error == nil {
			replyToUserID = replyTo.UserID
		}
	}

	commentID := uuid.New().String()
	c := social_models.CircleCommentModel{
		CommentID:        commentID,
		PostID:           req.PostID,
		CircleID:         p.CircleID,
		UserID:           identity.UserID(l.ctx),
		Content:          req.Content,
		ParentID:         req.ParentID,
		ReplyToCommentID: req.ReplyToCommentID,
		ReplyToUserID:    replyToUserID,
	}
	if err = l.svcCtx.DB.Create(&c).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "发布评论失败", Data: map[string]any{"postID": req.PostID, "userId": identity.UserID(l.ctx), "err": err.Error()}})
		return nil, fmt.Errorf("发布评论失败: %v", err)
	}

	// 拉用户信息
	userName, avatar, replyToUserName := "", "", ""
	queryIDs := []string{identity.UserID(l.ctx)}
	if replyToUserID != "" {
		queryIDs = append(queryIDs, replyToUserID)
	}
	userResp, _ := server.UserListInfo(l.ctx, nil, &servertype.UserListInfoReq{UserIdList: queryIDs})
	if userResp != nil {
		if info := userResp.UserInfo[identity.UserID(l.ctx)]; info != nil {
			userName = info.NickName
			avatar = info.Avatar
		}
		if replyToUserID != "" {
			if info := userResp.UserInfo[replyToUserID]; info != nil {
				replyToUserName = info.NickName
			}
		}
	}

	l.logger.Info(model.LogMsg{Text: "发布评论成功", Data: map[string]interface{}{"commentId": commentID, "postID": req.PostID, "userId": identity.UserID(l.ctx)}})

	return &types.CreateCommentRes{
		CommentID:        commentID,
		PostID:           req.PostID,
		UserID:           identity.UserID(l.ctx),
		UserName:         userName,
		Avatar:           avatar,
		Content:          req.Content,
		ParentID:         req.ParentID,
		ReplyToCommentID: req.ReplyToCommentID,
		ReplyToUserName:  replyToUserName,
		CreatedAt:        c.CreatedAt.String(),
	}, nil
}
