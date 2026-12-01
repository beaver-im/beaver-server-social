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

// Package main beaver-social 独立仓数据库初始化入口。
//
// 用法：go run main.go -db
//
// 对齐 beaver-server/main.go：本仓按域分库，负责 beaver_circle 与 beaver_moment，
// 只做建库与各域表结构初始化，不承载任何业务启停逻辑。
package main

import (
	"flag"
	"fmt"

	"github.com/beaver-im/beaver-server-social/core/coregorm"
	"github.com/beaver-im/beaver-server-social/app/social/social_models"
)

const (
	// 与 app/{circle,moment}/*/etc/*.yaml、deploy/{circle,moment}_*/*.yaml 的 Mysql.DataSource 一致
	serverDSN    = "root:123456@tcp(127.0.0.1:3306)/?charset=utf8mb4&parseTime=True&loc=Local"
	circleDSN    = "root:123456@tcp(127.0.0.1:3306)/beaver_circle?charset=utf8mb4&parseTime=True&loc=Local"
	momentDSN    = "root:123456@tcp(127.0.0.1:3306)/beaver_moment?charset=utf8mb4&parseTime=True&loc=Local"
	circleDBName = "beaver_circle"
	momentDBName = "beaver_moment"
)

type Options struct {
	DB bool
}

// go run main.go -db
func main() {
	var opt Options
	flag.BoolVar(&opt.DB, "db", false, "初始化 beaver_circle / beaver_moment 库表")
	flag.Parse()

	if !opt.DB {
		return
	}

	serverDB := coregorm.InitGorm(serverDSN)
	for _, name := range []string{circleDBName, momentDBName} {
		if err := serverDB.Exec("CREATE DATABASE IF NOT EXISTS `" + name + "` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci").Error; err != nil {
			fmt.Printf("创建数据库 %s 失败: %v\n", name, err)
			return
		}
	}

	circleDB := coregorm.InitGorm(circleDSN)
	circleDB.Exec("SET FOREIGN_KEY_CHECKS = 0")
	if err := circleDB.AutoMigrate(
		&social_models.CircleModel{},
		&social_models.CircleMemberModel{},
		&social_models.CircleJoinRequestModel{},
		&social_models.CircleInviteModel{},
		&social_models.CirclePostModel{},
		&social_models.CircleCommentModel{},
		&social_models.CircleLikeModel{},
	); err != nil {
		fmt.Printf("%s 表结构生成失败: %v\n", circleDBName, err)
		return
	}
	circleDB.Exec("SET FOREIGN_KEY_CHECKS = 1")
	fmt.Printf("%s 表结构生成成功\n", circleDBName)

	momentDB := coregorm.InitGorm(momentDSN)
	momentDB.Exec("SET FOREIGN_KEY_CHECKS = 0")
	if err := momentDB.AutoMigrate(
		&social_models.MomentModel{},
		&social_models.MomentCommentModel{},
		&social_models.MomentLikeModel{},
	); err != nil {
		fmt.Printf("%s 表结构生成失败: %v\n", momentDBName, err)
		return
	}
	momentDB.Exec("SET FOREIGN_KEY_CHECKS = 1")
	fmt.Printf("%s 表结构生成成功\n", momentDBName)
	fmt.Println("所有库表结构生成完成")
}
