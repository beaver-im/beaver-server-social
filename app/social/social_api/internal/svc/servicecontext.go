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

package svc

import (
	"github.com/beaver-im/beaver-server-social/remote/notification"
	"github.com/beaver-im/beaver-server-social/remote/relation"
	"github.com/beaver-im/beaver-server-social/remote/message"
	"github.com/beaver-im/beaver-server-social/remote/account"
	"github.com/go-redis/redis"
	"github.com/beaver-im/beaver-server-social/app/social/social_api/internal/config"
	appmiddleware "github.com/beaver-im/beaver-server-social/app/social/social_api/internal/middleware"
	"github.com/beaver-im/beaver-server-social/commonconfig"
	"github.com/beaver-im/beaver-server-social/core/coregorm"
	"github.com/beaver-im/beaver-server-social/core/coreredis"
	"github.com/beaver-im/beaver-server-social/core/corerocketmq"
	versionPkg "github.com/beaver-im/beaver-server-social/core/version"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

// ServiceContext 一个进程同时承载 circle / moment 两个模块，共用一个 beaver_social 连接。
type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB // beaver_social
	Redis  *redis.Client
	// circle 模块专用：增量同步版本号生成器 + 消息队列。
	VersionGen *versionPkg.VersionGenerator
	RocketMQ   *corerocketmq.Client
	// JwtS2s 机器面（受众 social:internal），转发到仓根 jwt.NewJwtS2s。
	JwtS2s rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	db := coregorm.InitGorm(c.Mysql.DataSource)
	redisClient := coreredis.InitRedis(c.Redis.Addr, c.Redis.Password, c.Redis.Db)
	mqClient := corerocketmq.InitRocketMQ(corerocketmq.Options{
		Addr:      c.RocketMQ.Addr,
		AccessKey: c.RocketMQ.AccessKey,
		SecretKey: c.RocketMQ.SecretKey,
	})

	if c.S2S.Secret == "" {
		panic("social_api S2S.Secret 未配置")
	}
	if len(c.S2S.Clients) == 0 {
		panic("social_api S2S.Clients 未配置")
	}
	// 出站 S2S：Load 解析层级注册表并灌各域地址，remote 包 Init 只灌密钥。
	commonconfig.Load(c.RemoteProxy)

	// fail-closed：social 用到 A 主体四个域，解析后地址缺一就别启动（换票也走 account）。
	beaverAddrs := []struct{ name, addr string }{
		{"account", commonconfig.BeaverAccountUrl},
		{"message", commonconfig.BeaverMessageUrl},
		{"relation", commonconfig.BeaverRelationUrl},
		{"notification", commonconfig.BeaverNotificationUrl},
	}
	for _, it := range beaverAddrs {
		if it.addr == "" {
			panic("social_api RemoteProxy." + it.name + " 未配置或未发现")
		}
	}

	account.Init(c.Name)
	message.Init(c.Name)
	relation.Init(c.Name)
	notification.Init(c.Name)

	return &ServiceContext{
		Config:     c,
		DB:         db,
		Redis:      redisClient,
		VersionGen: versionPkg.NewVersionGenerator(redisClient, db),
		RocketMQ:   mqClient,
		JwtS2s:     appmiddleware.NewJwtS2sMiddleware(c).Handle,
	}
}
