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

package comment

import (
	"github.com/beaver-im/beaver-server-social/remote/account"
	accounttype "github.com/beaver-im/beaver-server-social/types/remote/account"
	"github.com/beaver-im/beaver-server-social/remote/notification"
	notificationtype "github.com/beaver-im/beaver-server-social/types/remote/notification"
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/beaver-im/beaver-server-social/common/const/notifyconst"
	beaverlog "github.com/beaver-im/beaver-server-social/utils/beaverlog"
	"github.com/beaver-im/beaver-server-social/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-social/app/social/social_api/internal/svc"
	"github.com/beaver-im/beaver-server-social/app/social/social_api/internal/types"
	"github.com/beaver-im/beaver-server-social/app/social/social_models"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type CreateMomentCommentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewCreateMomentCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateMomentCommentLogic {
	return &CreateMomentCommentLogic{
		ctx:    ctx,
		logger: beaverlog.New("create_moment_comment", ctx),
		svcCtx: svcCtx,
	}
}

// CreateMomentComment 发表评论
func (l *CreateMomentCommentLogic) CreateMomentComment(req *types.CreateMomentCommentReq) (resp *types.CreateMomentCommentRes, err error) {
	content := strings.TrimSpace(req.Content)
	if content == "" {
		return nil, errors.New("comment content is empty")
	}

	parentId := strings.TrimSpace(req.ParentId)
	replyToCommentId := strings.TrimSpace(req.ReplyToCommentId)

	// 规则：存储只保留两层
	// - parentId 始终指向顶层评论（根）
	// - replyToCommentId 指向具体被回复的评论（可为顶层或子评论）
	var targetComment social_models.MomentCommentModel
	if replyToCommentId != "" {
		if err := l.svcCtx.DB.Where("comment_id = ? AND is_deleted = false", replyToCommentId).
			First(&targetComment).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("reply comment not found")
			}
			return nil, err
		}
		if targetComment.MomentID != req.MomentID {
			return nil, errors.New("comment not belong to moment")
		}
		// 顶层评论自身就是根；子评论的父就是根
		if targetComment.ParentID == "" {
			parentId = targetComment.CommentID
		} else {
			parentId = targetComment.ParentID
		}
	} else if parentId != "" {
		// 直接指定 parentId，要求它必须是顶层，防止出现第三层
		if err := l.svcCtx.DB.Where("comment_id = ? AND is_deleted = false", parentId).
			First(&targetComment).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("parent comment not found")
			}
			return nil, err
		}
		if targetComment.MomentID != req.MomentID {
			return nil, errors.New("comment not belong to moment")
		}
		if targetComment.ParentID != "" {
			return nil, errors.New("only support two-level comments")
		}
		// replyToCommentId 为空时，视为回复顶层
		replyToCommentId = targetComment.CommentID
	}

	comment := social_models.MomentCommentModel{
		CommentID:        uuid.New().String(),
		MomentID:         req.MomentID,
		UserID:           req.UserID,
		Content:          content,
		ParentID:         parentId,
		ReplyToCommentID: replyToCommentId,
	}

	if err := l.svcCtx.DB.Create(&comment).Error; err != nil {
		return nil, err
	}

	// 查询动态作者
	var moment social_models.MomentModel
	if err := l.svcCtx.DB.Where("moment_id = ? AND is_deleted = false", req.MomentID).
		First(&moment).Error; err != nil {
		return nil, errors.New("moment not found")
	}

	// 查询用户信息用于展示昵称和头像
	var userName, avatar string
	replyToUserName := ""
	userIdList := []string{req.UserID}
	if targetComment.UserID != "" {
		userIdList = append(userIdList, targetComment.UserID)
	}

	if len(userIdList) > 0 {
		userResp, err := account.UserListInfo(l.ctx, nil, &accounttype.UserListInfoReq{
			UserIDList: userIdList,
		})
		if err == nil && userResp.UserInfo != nil {
			if info := userResp.UserInfo[req.UserID]; info != nil {
				userName = info.NickName
				avatar = info.Avatar
			}
			if targetComment.UserID != "" {
				if info := userResp.UserInfo[targetComment.UserID]; info != nil {
					replyToUserName = info.NickName
				}
			}
		}
	}

	resp = &types.CreateMomentCommentRes{
		Id:               comment.CommentID,
		UserID:           comment.UserID,
		UserName:         userName,
		Avatar:           avatar,
		Content:          comment.Content,
		ParentId:         comment.ParentID,
		ReplyToCommentId: comment.ReplyToCommentID,
		ReplyToUserName:  replyToUserName,
		CreatedAt:        comment.CreatedAt.String(),
	}

	// 异步投递通知：评论 + 回复
	go func() {
		payloadMap := map[string]interface{}{
			"momentId":         req.MomentID,
			"commentId":        comment.CommentID,
			"content":          comment.Content,
			"parentId":         comment.ParentID,
			"replyToCommentId": comment.ReplyToCommentID,
		}
		payload, _ := json.Marshal(payloadMap)

		// 通知动态作者（评论）
		if moment.UserID != "" && moment.UserID != req.UserID {
			_, err := notification.PushEvent(l.ctx, nil, &notificationtype.PushEventReq{
				EventType:   notifyconst.EventTypeMomentComment,
				Category:    notifyconst.CategoryMoment,
				FromUserID:  req.UserID,
				TargetID:    req.MomentID,
				TargetType:  notifyconst.TargetTypeMoment,
				PayloadJSON: string(payload),
				ToUserIDs:   []string{moment.UserID},
				DedupHash:   comment.CommentID,
			})
			if err != nil {
				l.logger.Error(model.LogMsg{Text: "推送评论通知失败", Data: map[string]interface{}{"momentId": req.MomentID, "commentId": comment.CommentID, "err": err.Error()}})
			}
		}

		// 通知被回复的评论作者（回复）
		if targetComment.UserID != "" && targetComment.UserID != req.UserID && targetComment.UserID != moment.UserID {
			_, err := notification.PushEvent(l.ctx, nil, &notificationtype.PushEventReq{
				EventType:   notifyconst.EventTypeMomentCommentReply,
				Category:    notifyconst.CategoryMoment,
				FromUserID:  req.UserID,
				TargetID:    targetComment.CommentID,
				TargetType:  notifyconst.TargetTypeMomentComment,
				PayloadJSON: string(payload),
				ToUserIDs:   []string{targetComment.UserID},
				DedupHash:   comment.CommentID + "_reply",
			})
			if err != nil {
				l.logger.Error(model.LogMsg{Text: "推送回复通知失败", Data: map[string]interface{}{"momentId": req.MomentID, "commentId": comment.CommentID, "err": err.Error()}})
			}
		}
	}()

	l.logger.Info(model.LogMsg{
		Text: "朋友圈评论成功",
		Data: map[string]interface{}{
			"momentId":  req.MomentID,
			"commentId": comment.CommentID,
			"userId":    req.UserID,
		},
	})

	return resp, nil
}
