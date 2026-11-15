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

// S2S 内部编排面（/internal/Moment.*）：被 beaver-server（A 主体）通过 client_credentials 换票
// 后带 Bearer 调用。入参/出参均为 moment_rpc proto 类型，与 A 主体侧 S2S 客户端逐字段对齐。
//
// 语义：机器对机器，无终端用户身份，因此这里直连本模块 DB 做数据操作，不校验操作人权限
// （权限由调用方 beaver-server 在发起前保证）。这与公开 HTTP API（依赖 Beaver-User-Id header
// 的可见性/好友关系校验）是两套语义，互不覆盖。

package handler

import (
	"encoding/json"
	"net/http"

	"github.com/wsrh8888/beaver-server-social/app/moment/moment_api/internal/svc"
	"github.com/wsrh8888/beaver-server-social/app/moment/moment_models"
	moment_rpc "github.com/wsrh8888/beaver-server-social/app/moment/moment_rpc/types/moment_rpc"
	"beaver/common/response"
	"github.com/zeromicro/go-zero/rest"
)

// RegisterS2SHandlers 把内部编排面的业务端点挂上 S2S Bearer 验签中间件。
func RegisterS2SHandlers(server *rest.Server, ctx *svc.ServiceContext) {
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{ctx.InternalToken},
			[]rest.Route{
				{Method: http.MethodPost, Path: "/internal/Moment.ListMoments", Handler: MomentListMomentsHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Moment.UpdateMoment", Handler: MomentUpdateMomentHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Moment.ListMomentComments", Handler: MomentListMomentCommentsHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Moment.DeleteMomentComments", Handler: MomentDeleteMomentCommentsHandler(ctx)},
			}...,
		),
	)
}

func MomentListMomentsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req moment_rpc.ListMomentsReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		db := svcCtx.DB.Model(&moment_models.MomentModel{})
		// 不带任何过滤条件时（管理后台全量列表）也不过滤软删除，由调用方按 is_deleted 字段自行筛选；
		// 指定 moment_id / user_id / keywords 时按条件过滤，仍包含软删除记录（管理后台要能看到）。
		if req.MomentId != "" {
			db = db.Where("moment_id = ?", req.MomentId)
		}
		if req.UserId != "" {
			db = db.Where("user_id = ?", req.UserId)
		}
		if req.Keywords != "" {
			db = db.Where("content LIKE ?", "%"+req.Keywords+"%")
		}
		var total int64
		db.Count(&total)
		var moments []moment_models.MomentModel
		db.Order("created_at DESC").
			Offset(int((req.Page - 1) * req.PageSize)).
			Limit(int(req.PageSize)).
			Find(&moments)
		list := make([]*moment_rpc.MomentItem, 0, len(moments))
		for _, m := range moments {
			files := make([]*moment_rpc.MomentFileItem, 0)
			if m.Files != nil {
				for _, f := range *m.Files {
					files = append(files, &moment_rpc.MomentFileItem{FileKey: f.FileKey})
				}
			}
			list = append(list, &moment_rpc.MomentItem{
				MomentId:  m.MomentID,
				UserId:    m.UserID,
				Content:   m.Content,
				Files:     files,
				IsDeleted: m.IsDeleted,
				CreatedAt: m.CreatedAt.String(),
				UpdatedAt: m.UpdatedAt.String(),
			})
		}
		response.Response(r, w, &moment_rpc.ListMomentsRes{Total: total, List: list}, nil)
	}
}

func MomentUpdateMomentHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req moment_rpc.UpdateMomentReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		updates := map[string]interface{}{}
		if req.IsDeleted != nil {
			updates["is_deleted"] = *req.IsDeleted
		}
		if len(updates) > 0 {
			if err := svcCtx.DB.Model(&moment_models.MomentModel{}).Where("moment_id = ?", req.MomentId).Updates(updates).Error; err != nil {
				response.Response(r, w, nil, err)
				return
			}
		}
		response.Response(r, w, &moment_rpc.UpdateMomentRes{}, nil)
	}
}

func MomentListMomentCommentsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req moment_rpc.ListMomentCommentsReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		db := svcCtx.DB.Model(&moment_models.MomentCommentModel{}).Where("moment_id = ?", req.MomentId)
		var total int64
		db.Count(&total)
		var comments []moment_models.MomentCommentModel
		db.Offset(int((req.Page - 1) * req.PageSize)).
			Limit(int(req.PageSize)).
			Order("created_at DESC").
			Find(&comments)
		list := make([]*moment_rpc.MomentCommentItem, 0, len(comments))
		for _, c := range comments {
			list = append(list, &moment_rpc.MomentCommentItem{
				CommentId: c.CommentID,
				MomentId:  c.MomentID,
				UserId:    c.UserID,
				Content:   c.Content,
				CreatedAt: c.CreatedAt.String(),
				UpdatedAt: c.UpdatedAt.String(),
			})
		}
		response.Response(r, w, &moment_rpc.ListMomentCommentsRes{Total: total, List: list}, nil)
	}
}

func MomentDeleteMomentCommentsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req moment_rpc.DeleteMomentCommentsReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		if len(req.CommentIds) > 0 {
			if err := svcCtx.DB.Model(&moment_models.MomentCommentModel{}).Where("comment_id IN ?", req.CommentIds).Update("is_deleted", true).Error; err != nil {
				response.Response(r, w, nil, err)
				return
			}
		}
		response.Response(r, w, &moment_rpc.DeleteMomentCommentsRes{}, nil)
	}
}
