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

package config

import (
	"github.com/wsrh8888/beaver-server-social/middleware/jwt"
	"github.com/wsrh8888/beaver-server-social/commonconfig"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	Mysql struct {
		DataSource string
	}
	Redis struct {
		Addr     string
		Password string
		Db       int
	}
	Etcd     string
	Domain   string // 对外域名，如 http://192.168.3.4:20800
	RocketMQ struct {
		Addr string
	}
	// Server A 主体（beaver-server）唯一入口：gateway_api 地址 + 本团队一套 S2S 凭据。
	// 队内多进程、etcd、各业务端口都不在此登记；remote/server 只基于 ServerUrl 拼 /api/... 路径。
	Server commonconfig.Server `json:",optional"`
	// RemoteProxy 只登记其它团队（各自独立的产品整体）的入口，A 主体不在此登记。
	RemoteProxy commonconfig.RemoteProxy `json:",optional"`
	// S2S 服务间调用入站凭据（被调方，也是凭据发放方）。机制同 beaver-doc 的 doc_api：
	// client_credentials 换票 + Bearer 验签，fail-closed。
	S2S struct {
		Secret  string                     `json:",optional"`
		Clients map[string]jwt.ClientEntry `json:",optional"`
	}
}
