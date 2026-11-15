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

package handler

import (
	"encoding/json"
	"net/http"

	"github.com/wsrh8888/beaver-server-social/app/moment/moment_api/internal/config"
	"github.com/wsrh8888/beaver-server-social/middleware/jwt"
)

// TokenHandler 内部编排面的 /internal/token 端点：OAuth2 client_credentials 换发 JWT access token。
//
// 调用方（beaver-server）拿 client_id + client_secret 来换；校验通过用本面 S2S.Secret 签发
// 一个受众为 moment:internal 的 Bearer。该端点本身不要求 Bearer（否则换不到），靠 client_secret 鉴权。
func TokenHandler(c config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		clientID, clientSecret := parseClientCredentials(r)
		scopes, ok := jwt.AuthenticateClient(c.S2S.Clients, clientID, clientSecret)
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid_client"})
			return
		}
		signed, err := jwt.Issue(c.S2S.Secret, c.Name, clientID, "moment:internal", scopes, jwt.S2STTL)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"access_token": signed,
			"token_type":   "Bearer",
			"expires_in":   int(jwt.S2STTL.Seconds()),
		})
	}
}

// parseClientCredentials 从 Basic Auth 或表单取 client_id / client_secret。
func parseClientCredentials(r *http.Request) (string, string) {
	if id, secret, ok := r.BasicAuth(); ok {
		return id, secret
	}
	_ = r.ParseForm()
	return r.PostForm.Get("client_id"), r.PostForm.Get("client_secret")
}
