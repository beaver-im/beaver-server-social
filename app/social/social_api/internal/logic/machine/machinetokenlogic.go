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

package machine

import (
	"context"
	"errors"

	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/svc"
	"github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/types"
	"github.com/wsrh8888/beaver-server-social/middleware/jwt"
)

type MachineTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 机器票换发：校验 clientId/clientSecret 后签发受众为 social:internal 的 Bearer
func NewMachineTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MachineTokenLogic {
	return &MachineTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("MachineToken", ctx),
	}
}

func (l *MachineTokenLogic) MachineToken(req *types.MachineTokenReq) (resp *types.MachineTokenRes, err error) {
	scopes, ok := jwt.AuthenticateClient(l.svcCtx.Config.S2S.Clients, req.ClientId, req.ClientSecret)
	if !ok {
		l.logger.Error(model.LogMsg{
			Text: "机器票换发失败：client 凭据无效",
			Data: map[string]any{"clientId": req.ClientId},
		})
		return nil, errors.New("invalid_client")
	}

	signed, err := jwt.Issue(l.svcCtx.Config.S2S.Secret, l.svcCtx.Config.Name, req.ClientId, "social:internal", scopes, jwt.S2STTL)
	if err != nil {
		return nil, err
	}

	return &types.MachineTokenRes{
		AccessToken: signed,
		TokenType:   "Bearer",
		ExpiresIn:   int64(jwt.S2STTL.Seconds()),
	}, nil
}
