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
	"github.com/wsrh8888/beaver-server-social/core/coregorm"
	"github.com/wsrh8888/beaver-server-social/core/coreredis"
	"github.com/wsrh8888/beaver-server-social/core/corerocketmq"
	versionPkg "github.com/wsrh8888/beaver-server-social/core/version"
	"github.com/wsrh8888/beaver-server-social/utils/beaverlog"
	"github.com/go-redis/redis"
	"github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/config"
	appmiddleware "github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/middleware"
	"github.com/wsrh8888/beaver-server-social/commonconfig"
	"github.com/wsrh8888/beaver-server-social/remote/server"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

// ServiceContext 一个进程同时承载 circle / moment 两个模块，按域分库各自持有连接。
type ServiceContext struct {
	Config   config.Config
	DB       *gorm.DB // beaver_circle
	MomentDB *gorm.DB // beaver_moment
	Redis    *redis.Client
	// circle 模块专用：增量同步版本号生成器 + 消息队列。
	VersionGen *versionPkg.VersionGenerator
	RocketMQ   *corerocketmq.Client
	// JwtS2s 机器面（受众 social:internal），转发到仓根 jwt.NewJwtS2s。
	JwtS2s rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	circleDB := coregorm.InitGorm(c.Mysql.DataSource)
	momentDB := coregorm.InitGorm(c.MomentMysql.DataSource)
	redisClient := coreredis.InitRedis(c.Redis.Addr, c.Redis.Password, c.Redis.Db)
	mqClient := corerocketmq.InitRocketMQ(corerocketmq.Options{
		Addr:      c.RocketMQ.Addr,
		AccessKey: c.RocketMQ.AccessKey,
		SecretKey: c.RocketMQ.SecretKey,
	})
	beaverlog.SetRocketMQ(mqClient)

	if c.S2S.Secret == "" {
		panic("social_api S2S.Secret 未配置")
	}
	if len(c.S2S.Clients) == 0 {
		panic("social_api S2S.Clients 未配置")
	}
	if c.RemoteProxy.Beaver.BaseURL == "" {
		panic("social_api RemoteProxy.Beaver.BaseURL 未配置（A 主体 gateway_api 唯一入口）")
	}
	commonconfig.Load(c.RemoteProxy)
	server.Init(c.Name, c.RemoteProxy.Beaver.ClientSecret)

	return &ServiceContext{
		Config:        c,
		DB:            circleDB,
		MomentDB:      momentDB,
		Redis:         redisClient,
		VersionGen:    versionPkg.NewVersionGenerator(redisClient, circleDB),
		RocketMQ:  mqClient,
		JwtS2s:    appmiddleware.NewJwtS2sMiddleware(c).Handle,
	}
}
