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
	"fmt"

	mqwsconst "github.com/beaver-im/beaver-server-social/common/const/mqwsconst"
	"github.com/beaver-im/beaver-server-social/common/wsEnum/wsCommandConst"
	"github.com/beaver-im/beaver-server-social/common/wsEnum/wsTypeConst"
	beaverlog "github.com/beaver-im/beaver-server-social/utils/beaverlog"
	"github.com/beaver-im/beaver-server-social/utils/beaverlog/model"

	"github.com/beaver-im/beaver-server-social/app/social/social_api/internal/svc"
	"github.com/beaver-im/beaver-server-social/app/social/social_api/internal/types"
	"github.com/beaver-im/beaver-server-social/app/social/social_models"
	server "github.com/beaver-im/beaver-server-social/remote/server"
	servertype "github.com/beaver-im/beaver-server-social/types/remote/server"

	"strings"

	"github.com/google/uuid"
)

type CreateCircleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewCreateCircleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCircleLogic {
	return &CreateCircleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("create_circle", ctx),
	}
}

func (l *CreateCircleLogic) CreateCircle(req *types.CreateCircleReq) (resp *types.CreateCircleRes, err error) {
	circleID := uuid.New().String()
	circleVersion := l.svcCtx.VersionGen.GetNextVersion("circles", "circle_id", circleID)

	circle := social_models.CircleModel{
		CircleID:    circleID,
		Name:        req.Name,
		Description: req.Description,
		Avatar:      req.Avatar,
		CreatorID:   req.UserID,
		JoinType:    req.JoinType,
		Version:     circleVersion,
	}
	if err = l.svcCtx.DB.Create(&circle).Error; err != nil {
		return nil, fmt.Errorf("创建圈子失败: %v", err)
	}

	// 创建者自动成为圈主
	member := social_models.CircleMemberModel{
		CircleID: circleID,
		UserID:   req.UserID,
		Role:     1,
	}
	if err = l.svcCtx.DB.Create(&member).Error; err != nil {
		return nil, fmt.Errorf("创建圈主成员失败: %v", err)
	}

	inviteCode := strings.ReplaceAll(uuid.New().String(), "-", "")[:16]
	if err = l.svcCtx.DB.Create(&social_models.CircleInviteModel{
		Token:     inviteCode,
		CircleID:  circleID,
		CreatorID: req.UserID,
		ExpireAt:  0,
		MaxUses:   0,
		Status:    1,
	}).Error; err != nil {
		return nil, fmt.Errorf("创建圈子邀请失败: %v", err)
	}

	conversationID := fmt.Sprintf("circle_%s", circleID)

	go func() {
		ctx := context.Background()

		_, initErr := server.InitializeConversation(ctx, nil, &servertype.InitializeConversationReq{
			ConversationID: conversationID,
			Type:           3,
			UserIDs:        []string{req.UserID},
		})
		if initErr != nil {
			l.logger.Error(model.LogMsg{
				Text: "初始化圈子会话失败",
				Data: map[string]interface{}{"circleId": circleID, "err": initErr.Error()},
			})
			return
		}

		_, notifyErr := server.SendNotificationMessage(ctx, nil, &servertype.SendNotificationMessageReq{
			ConversationID: conversationID,
			MessageType:    2,
			Content:        fmt.Sprintf("%s 创建了圈子", req.UserID),
			RelatedUserID:  req.UserID,
		})
		if notifyErr != nil {
			l.logger.Error(model.LogMsg{
				Text: "发送圈子创建通知失败",
				Data: map[string]interface{}{"circleId": circleID, "err": notifyErr.Error()},
			})
		}

		// 推送圈子资料变更，客户端同步本地 circles 表后会话列表才能 join 名称/头像
		payload := map[string]interface{}{
			"command":  wsCommandConst.CIRCLE_OPERATION,
			"type":     wsTypeConst.CircleReceive,
			"senderId": req.UserID,
			"targetId": req.UserID,
			"body": map[string]interface{}{
				"tables": []map[string]interface{}{
					{
						"table": "circles",
						"data": []map[string]interface{}{
							{
								"version":  circleVersion,
								"circleId": circleID,
							},
						},
					},
				},
			},
			"conversationId": conversationID,
		}
		if err := l.svcCtx.RocketMQ.SendMessage(ctx, mqwsconst.TopicRealtimeSync, payload); err != nil {
			l.logger.Error(model.LogMsg{
				Text: "推送圈子资料同步失败",
				Data: map[string]interface{}{"circleId": circleID, "err": err.Error()},
			})
		}
	}()

	l.logger.Info(model.LogMsg{
		Text: "圈子创建成功",
		Data: map[string]interface{}{"circleId": circleID, "userId": req.UserID},
	})

	return &types.CreateCircleRes{
		CircleID:    circleID,
		Name:        circle.Name,
		Description: circle.Description,
		Avatar:      circle.Avatar,
		JoinType:    circle.JoinType,
		CreatorID:   circle.CreatorID,
		CreatedAt:   circle.CreatedAt.String(),
	}, nil
}
