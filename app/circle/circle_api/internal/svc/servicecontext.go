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

package svc

import (
	"context"

	"beaver/app/message/message_rpc/types/chat_rpc"
	"github.com/wsrh8888/beaver-server-social/app/circle/circle_api/internal/config"
	"github.com/wsrh8888/beaver-server-social/middleware/jwt"
	"github.com/wsrh8888/beaver-server-social/remote/server"
	accttypes "beaver/app/account/account_rpc/types"
	"beaver/core/coregorm"
	"beaver/core/coreredis"
	"beaver/core/corerocketmq"
	versionPkg "beaver/core/version"
	"beaver/utils/beaverlog"

	"github.com/go-redis/redis"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

// CoreUser A 主体用户能力（本面只用到批量用户信息查询），由 S2S 客户端实现。
type CoreUser interface {
	UserListInfo(ctx context.Context, in *accttypes.UserListInfoReq) (*accttypes.UserListInfoRes, error)
}

// CoreChat A 主体会话能力（建圈/加圈后初始化会话、发会话内系统通知），由 S2S 客户端实现。
type CoreChat interface {
	InitializeConversation(ctx context.Context, in *chat_rpc.InitializeConversationReq) (*chat_rpc.InitializeConversationRes, error)
	SendNotificationMessage(ctx context.Context, in *chat_rpc.SendNotificationMessageReq) (*chat_rpc.SendNotificationMessageRes, error)
}

type ServiceContext struct {
	Config     config.Config
	DB         *gorm.DB
	Redis      *redis.Client
	VersionGen *versionPkg.VersionGenerator
	// Server A 主体核心能力 S2S 出站客户端（User/Chat 能力都经它）。
	Server *server.Client
	UserRpc CoreUser
	ChatRpc CoreChat
	RocketMQ *corerocketmq.Client
	// InternalToken 内部编排面（/internal/*）的 S2S Bearer 验签闸门（密钥来自 S2S.Secret，
	// 受众 circle:internal）。路由级中间件，不是全局身份校验。
	InternalToken rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	mysqlDb := coregorm.InitGorm(c.Mysql.DataSource)
	redisClient := coreredis.InitRedis(c.Redis.Addr, c.Redis.Password, c.Redis.Db)
	mqClient := corerocketmq.InitRocketMQ(c.RocketMQ.Addr)
	beaverlog.SetRocketMQ(mqClient)

	// 构造期 fail-closed：S2S 密钥没配 / 注册表缺项，内部面整体不可用，绝不退化成「无令牌可调」。
	if c.S2S.Secret == "" {
		panic("circle_api S2S.Secret 未配置")
	}
	if len(c.S2S.Clients) == 0 {
		panic("circle_api S2S.Clients 未配置")
	}
	if c.Server.BaseURL == "" {
		panic("circle_api Server.BaseURL 未配置（调 A 主体核心能力的出站端点）")
	}

	// A 主体核心能力统一走 S2S 出站客户端（一个实例共享 token 缓存）。
	core := server.New(c.Server)

	return &ServiceContext{
		Config:        c,
		DB:            mysqlDb,
		Redis:         redisClient,
		VersionGen:    versionPkg.NewVersionGenerator(redisClient, mysqlDb),
		Server:        core,
		UserRpc:       core,
		ChatRpc:       core,
		RocketMQ:      mqClient,
		InternalToken: jwt.NewS2S(c.S2S.Secret, "circle:internal"),
	}
}
