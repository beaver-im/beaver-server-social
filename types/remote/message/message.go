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

type InitializeConversationReq struct {
	ConversationID string   `json:"conversationId,omitempty"`
	Type           int32    `json:"type,omitempty"`
	UserIDs        []string `json:"userIds,omitempty"`
}

type InitializeConversationRes struct {
	ConversationID string `json:"conversationId,omitempty"`
}

type SendNotificationMessageReq struct {
	ConversationID string   `json:"conversationId,omitempty"`
	MessageType    int32    `json:"messageType,omitempty"`
	Content        string   `json:"content,omitempty"`
	RelatedUserID  string   `json:"relatedUserId,omitempty"`
	ReadUserIDs    []string `json:"readUserIds,omitempty"`
}

type SendNotificationMessageRes struct {
	MessageID string `json:"messageId,omitempty"`
}