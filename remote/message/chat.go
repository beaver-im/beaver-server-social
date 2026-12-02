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

package message

import (
	"context"
	"net/http"

	messagetype "github.com/beaver-im/beaver-server-social/types/remote/message"
)

func InitializeConversation(ctx context.Context, header http.Header, body *messagetype.InitializeConversationReq) (*messagetype.InitializeConversationRes, error) {
	return Post[messagetype.InitializeConversationRes](ctx, "/beaver/api/message/chat/v1/initialize_conversation", header, body)
}

func SendNotificationMessage(ctx context.Context, header http.Header, body *messagetype.SendNotificationMessageReq) (*messagetype.SendNotificationMessageRes, error) {
	return Post[messagetype.SendNotificationMessageRes](ctx, "/beaver/api/message/chat/v1/send_notification_message", header, body)
}