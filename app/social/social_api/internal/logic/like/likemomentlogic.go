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

package like

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/wsrh8888/beaver-server-social/pkg/app/notification/notification_models/notification"
	beaverlog "github.com/wsrh8888/beaver-server-social/pkg/utils/beaverlog"
	"github.com/wsrh8888/beaver-server-social/pkg/utils/beaverlog/model"

	"github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/svc"
	"github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/types"
	"github.com/wsrh8888/beaver-server-social/app/social/social_models"
	server "github.com/wsrh8888/beaver-server-social/remote/server"
	servertype "github.com/wsrh8888/beaver-server-social/types/remote/server"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type LikeMomentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewLikeMomentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LikeMomentLogic {
	return &LikeMomentLogic{
		ctx:    ctx,
		logger: beaverlog.New("like_moment", ctx),
		svcCtx: svcCtx,
	}
}

func (l *LikeMomentLogic) LikeMoment(req *types.LikeMomentReq) (resp *types.LikeMomentRes, err error) {
	var like social_models.MomentLikeModel
	var likeId string

	// 查询动态作者
	var moment social_models.MomentModel
	if err := l.svcCtx.MomentDB.Where("moment_id = ? AND is_deleted = false", req.MomentID).
		First(&moment).Error; err != nil {
		return nil, errors.New("moment not found")
	}

	if req.Status {
		// 点赞操作
		like = social_models.MomentLikeModel{
			LikeID:   uuid.New().String(),
			MomentID: req.MomentID,
			UserID:   req.UserID,
		}

		// 检查是否已点赞
		result := l.svcCtx.MomentDB.Where("moment_id = ? AND user_id = ?", req.MomentID, req.UserID).First(&like)
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 未找到记录，进行点赞
			if err := l.svcCtx.MomentDB.Create(&like).Error; err != nil {
				return nil, err
			}
			likeId = like.LikeID
		} else if result.Error != nil {
			// 其他错误
			return nil, result.Error
		} else {
			// 记录存在，如果被软删除了则恢复
			if like.IsDeleted {
				if err := l.svcCtx.MomentDB.Model(&like).Update("is_deleted", false).Error; err != nil {
					return nil, err
				}
				likeId = like.LikeID
			}
			// 如果记录存在且未被删除，则无需操作
			if !like.IsDeleted {
				return &types.LikeMomentRes{}, nil
			}
		}
	} else {
		// 取消点赞操作（软删除）
		var existing social_models.MomentLikeModel
		res := l.svcCtx.MomentDB.Where("moment_id = ? AND user_id = ? AND is_deleted = false", req.MomentID, req.UserID).First(&existing)
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			return &types.LikeMomentRes{}, nil
		}
		if res.Error != nil {
			return nil, res.Error
		}
		if err := l.svcCtx.MomentDB.Model(&existing).Update("is_deleted", true).Error; err != nil {
			return nil, err
		}
		likeId = existing.LikeID
	}

	// 异步推送通知
	go func() {
		// 作者等于自己则不推
		if moment.UserID == "" || moment.UserID == req.UserID {
			return
		}
		payload, _ := json.Marshal(map[string]interface{}{
			"momentId": req.MomentID,
			"likeId":   likeId,
			"userId":   req.UserID,
			"status":   req.Status,
		})
		eventType := notification_models.EventTypeMomentLike
		if !req.Status {
			eventType = notification_models.EventTypeMomentUnlike
		}
		_, err := server.PushEvent(l.ctx, nil, &servertype.PushEventReq{
			EventType:   eventType,
			Category:    notification_models.CategoryMoment,
			FromUserId:  req.UserID,
			TargetId:    req.MomentID,
			TargetType:  notification_models.TargetTypeMoment,
			PayloadJson: string(payload),
			ToUserIds:   []string{moment.UserID},
			DedupHash:   likeId + "_" + eventType,
		})
		if err != nil {
			l.logger.Error(model.LogMsg{Text: "推送点赞通知失败", Data: map[string]interface{}{"momentId": req.MomentID, "userId": req.UserID, "status": req.Status, "err": err.Error()}})
		}
	}()

	l.logger.Info(model.LogMsg{
		Text: "朋友圈点赞操作成功",
		Data: map[string]interface{}{
			"momentId": req.MomentID,
			"userId":   req.UserID,
			"status":   req.Status,
		},
	})

	return &types.LikeMomentRes{}, nil
}
