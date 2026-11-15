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

// S2S 内部编排面（/internal/Circle.*）：被 beaver-server（A 主体）通过 client_credentials 换票
// 后带 Bearer 调用。入参/出参均为 circle_rpc proto 类型，与 A 主体侧 S2S 客户端逐字段对齐。
//
// 语义：机器对机器，无终端用户身份，因此这里直连本模块 DB 做数据操作，不校验操作人权限
// （权限由调用方 beaver-server 在发起前保证）。这与公开 HTTP API（social_api 的 /api/*，
// 依赖 Beaver-User-Id header 做权限校验）是两套语义，互不覆盖。

package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"beaver/common/response"
	moment "github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/handler/moment"
	"github.com/wsrh8888/beaver-server-social/app/social/social_api/internal/svc"
	"github.com/wsrh8888/beaver-server-social/app/social/social_models"
	circle_rpc "github.com/wsrh8888/beaver-server-social/app/social/social_rpc/types/circle_rpc"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

// RegisterS2SHandlers 把内部编排面的业务端点挂上 S2S Bearer 验签中间件。
func RegisterS2SHandlers(server *rest.Server, ctx *svc.ServiceContext) {
	server.AddRoutes(
		rest.WithMiddlewares(
			[]rest.Middleware{ctx.InternalToken},
			[]rest.Route{
				{Method: http.MethodPost, Path: "/internal/Moment.ListMoments", Handler: moment.MomentListMomentsHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Moment.UpdateMoment", Handler: moment.MomentUpdateMomentHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Moment.ListMomentComments", Handler: moment.MomentListMomentCommentsHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Moment.DeleteMomentComments", Handler: moment.MomentDeleteMomentCommentsHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Circle.GetCircleList", Handler: CircleGetCircleListHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Circle.UpdateCircle", Handler: CircleUpdateCircleHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Circle.GetCircleMembers", Handler: CircleGetCircleMembersHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Circle.GetUserCircleRole", Handler: CircleGetUserCircleRoleHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Circle.GetUserCircleIDs", Handler: CircleGetUserCircleIDsHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Circle.GetCircleVersions", Handler: CircleGetCircleVersionsHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Circle.ListPosts", Handler: CircleListPostsHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Circle.DeletePost", Handler: CircleDeletePostHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Circle.ListComments", Handler: CircleListCommentsHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Circle.DeleteComment", Handler: CircleDeleteCommentHandler(ctx)},
				{Method: http.MethodPost, Path: "/internal/Circle.RemoveCircleMembers", Handler: CircleRemoveCircleMembersHandler(ctx)},
			}...,
		),
	)
}

func CircleGetCircleListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req circle_rpc.GetCircleListReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		db := svcCtx.DB.Model(&social_models.CircleModel{}).Where("is_deleted = ?", false)
		if req.CircleId != "" {
			db = db.Where("circle_id = ?", req.CircleId)
		}
		if req.UserId != "" {
			var ids []string
			svcCtx.DB.Model(&social_models.CircleMemberModel{}).Where("user_id = ?", req.UserId).Pluck("circle_id", &ids)
			db = db.Where("circle_id IN ?", ids)
		}
		if req.Keywords != "" {
			db = db.Where("name LIKE ? OR description LIKE ?", "%"+req.Keywords+"%", "%"+req.Keywords+"%")
		}
		var total int64
		db.Count(&total)
		var circles []social_models.CircleModel
		db.Order("created_at DESC").
			Offset(int((req.Page - 1) * req.PageSize)).
			Limit(int(req.PageSize)).
			Find(&circles)
		circleIDs := make([]string, 0, len(circles))
		for _, c := range circles {
			circleIDs = append(circleIDs, c.CircleID)
		}
		memberCountMap := countMembersByCircleIDs(svcCtx, circleIDs)
		postCountMap := countPostsByCircleIDs(svcCtx, circleIDs)
		list := make([]*circle_rpc.CircleItem, 0, len(circles))
		for _, c := range circles {
			list = append(list, &circle_rpc.CircleItem{
				CircleId:    c.CircleID,
				Name:        c.Name,
				Description: c.Description,
				Avatar:      c.Avatar,
				CreatorId:   c.CreatorID,
				JoinType:    int32(c.JoinType),
				MemberCount: memberCountMap[c.CircleID],
				PostCount:   postCountMap[c.CircleID],
				IsDeleted:   c.IsDeleted,
				CreatedAt:   c.CreatedAt.String(),
				UpdatedAt:   c.UpdatedAt.String(),
			})
		}
		response.Response(r, w, &circle_rpc.GetCircleListRes{Total: total, List: list}, nil)
	}
}

func CircleUpdateCircleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req circle_rpc.UpdateCircleReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		updates := map[string]interface{}{}
		if req.IsDeleted != nil {
			updates["is_deleted"] = *req.IsDeleted
		}
		if len(updates) > 0 {
			if err := svcCtx.DB.Model(&social_models.CircleModel{}).Where("circle_id = ?", req.CircleId).Updates(updates).Error; err != nil {
				response.Response(r, w, nil, err)
				return
			}
		}
		response.Response(r, w, &circle_rpc.UpdateCircleRes{}, nil)
	}
}

func CircleGetCircleMembersHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req circle_rpc.GetCircleMembersReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		var total int64
		var members []social_models.CircleMemberModel
		svcCtx.DB.Model(&social_models.CircleMemberModel{}).Where("circle_id = ?", req.CircleId).Count(&total)
		svcCtx.DB.Where("circle_id = ?", req.CircleId).
			Offset(int((req.Page - 1) * req.PageSize)).
			Limit(int(req.PageSize)).
			Find(&members)
		list := make([]*circle_rpc.CircleMemberItem, 0, len(members))
		for _, m := range members {
			list = append(list, &circle_rpc.CircleMemberItem{
				CircleId: m.CircleID,
				UserId:   m.UserID,
				Role:     int32(m.Role),
			})
		}
		response.Response(r, w, &circle_rpc.GetCircleMembersRes{Total: total, List: list}, nil)
	}
}

func CircleGetUserCircleRoleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req circle_rpc.GetUserCircleRoleReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		var m social_models.CircleMemberModel
		err := svcCtx.DB.Where("circle_id = ? AND user_id = ?", req.CircleId, req.UserId).First(&m).Error
		role := int32(0)
		if err == nil {
			role = int32(m.Role)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			response.Response(r, w, nil, err)
			return
		}
		response.Response(r, w, &circle_rpc.GetUserCircleRoleRes{Role: role}, nil)
	}
}

func CircleGetUserCircleIDsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req circle_rpc.GetUserCircleIDsReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		var ids []string
		svcCtx.DB.Model(&social_models.CircleMemberModel{}).Where("user_id = ?", req.UserId).Pluck("circle_id", &ids)
		response.Response(r, w, &circle_rpc.GetUserCircleIDsRes{CircleIds: ids}, nil)
	}
}

func CircleGetCircleVersionsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req circle_rpc.GetCircleVersionsReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		var members []social_models.CircleMemberModel
		svcCtx.DB.Where("user_id = ?", req.UserId).Find(&members)
		if len(members) == 0 {
			response.Response(r, w, &circle_rpc.GetCircleVersionsRes{List: []*circle_rpc.CircleVersionItem{}}, nil)
			return
		}
		circleIDs := make([]string, 0, len(members))
		roleMap := make(map[string]int32)
		for _, m := range members {
			circleIDs = append(circleIDs, m.CircleID)
			roleMap[m.CircleID] = int32(m.Role)
		}
		var circles []social_models.CircleModel
		svcCtx.DB.Where("circle_id IN ? AND version > ?", circleIDs, req.Version).Find(&circles)
		ids := make([]string, 0, len(circles))
		for _, c := range circles {
			ids = append(ids, c.CircleID)
		}
		memberCountMap := countMembersByCircleIDs(svcCtx, ids)
		list := make([]*circle_rpc.CircleVersionItem, 0, len(circles))
		for _, c := range circles {
			role := roleMap[c.CircleID]
			if c.IsDeleted {
				role = 0
			}
			list = append(list, &circle_rpc.CircleVersionItem{
				CircleId:    c.CircleID,
				Name:        c.Name,
				Avatar:      c.Avatar,
				MemberCount: memberCountMap[c.CircleID],
				Role:        role,
				Version:     c.Version,
			})
		}
		response.Response(r, w, &circle_rpc.GetCircleVersionsRes{List: list}, nil)
	}
}

func CircleListPostsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req circle_rpc.ListPostsReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		db := svcCtx.DB.Model(&social_models.CirclePostModel{}).Where("circle_id = ?", req.CircleId)
		var total int64
		db.Count(&total)
		var posts []social_models.CirclePostModel
		db.Offset(int((req.Page - 1) * req.PageSize)).
			Limit(int(req.PageSize)).
			Order("created_at DESC").
			Find(&posts)
		list := make([]*circle_rpc.PostItem, 0, len(posts))
		for _, p := range posts {
			list = append(list, &circle_rpc.PostItem{
				PostId:    p.PostID,
				CircleId:  p.CircleID,
				UserId:    p.UserID,
				Content:   p.Content,
				IsDeleted: p.IsDeleted,
				CreatedAt: p.CreatedAt.String(),
				// CommentCount / LikeCount 暂置 0（管理后台列表暂不需要，按需再加独立计数查询）。
			})
		}
		response.Response(r, w, &circle_rpc.ListPostsRes{Total: total, List: list}, nil)
	}
}

func CircleDeletePostHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req circle_rpc.DeletePostReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		if err := svcCtx.DB.Model(&social_models.CirclePostModel{}).Where("post_id = ?", req.PostId).Update("is_deleted", true).Error; err != nil {
			response.Response(r, w, nil, err)
			return
		}
		response.Response(r, w, &circle_rpc.DeletePostRes{}, nil)
	}
}

func CircleListCommentsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req circle_rpc.ListCommentsReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		db := svcCtx.DB.Model(&social_models.CircleCommentModel{}).Where("post_id = ?", req.PostId)
		var total int64
		db.Count(&total)
		var comments []social_models.CircleCommentModel
		db.Offset(int((req.Page - 1) * req.PageSize)).
			Limit(int(req.PageSize)).
			Order("created_at DESC").
			Find(&comments)
		list := make([]*circle_rpc.CommentItem, 0, len(comments))
		for _, c := range comments {
			list = append(list, &circle_rpc.CommentItem{
				CommentId: c.CommentID,
				PostId:    c.PostID,
				UserId:    c.UserID,
				Content:   c.Content,
				IsDeleted: c.IsDeleted,
				CreatedAt: c.CreatedAt.String(),
			})
		}
		response.Response(r, w, &circle_rpc.ListCommentsRes{Total: total, List: list}, nil)
	}
}

func CircleDeleteCommentHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req circle_rpc.DeleteCommentReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		if err := svcCtx.DB.Model(&social_models.CircleCommentModel{}).Where("comment_id = ?", req.CommentId).Update("is_deleted", true).Error; err != nil {
			response.Response(r, w, nil, err)
			return
		}
		response.Response(r, w, &circle_rpc.DeleteCommentRes{}, nil)
	}
}

func CircleRemoveCircleMembersHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req circle_rpc.RemoveCircleMembersReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Response(r, w, nil, err)
			return
		}
		if len(req.UserIds) > 0 {
			if err := svcCtx.DB.Where("circle_id = ? AND user_id IN ?", req.CircleId, req.UserIds).Delete(&social_models.CircleMemberModel{}).Error; err != nil {
				response.Response(r, w, nil, err)
				return
			}
		}
		response.Response(r, w, &circle_rpc.RemoveCircleMembersRes{}, nil)
	}
}

// countMembersByCircleIDs 批量统计各圈子的成员数（用于列表展示）。
func countMembersByCircleIDs(svcCtx *svc.ServiceContext, circleIDs []string) map[string]int64 {
	m := make(map[string]int64)
	if len(circleIDs) == 0 {
		return m
	}
	var rows []struct {
		CircleId string
		Cnt      int64
	}
	svcCtx.DB.Model(&social_models.CircleMemberModel{}).
		Select("circle_id, COUNT(*) as cnt").
		Where("circle_id IN ?", circleIDs).
		Group("circle_id").
		Scan(&rows)
	for _, row := range rows {
		m[row.CircleId] = row.Cnt
	}
	return m
}

// countPostsByCircleIDs 批量统计各圈子的帖子数（未删除）。
func countPostsByCircleIDs(svcCtx *svc.ServiceContext, circleIDs []string) map[string]int64 {
	m := make(map[string]int64)
	if len(circleIDs) == 0 {
		return m
	}
	var rows []struct {
		CircleId string
		Cnt      int64
	}
	svcCtx.DB.Model(&social_models.CirclePostModel{}).
		Select("circle_id, COUNT(*) as cnt").
		Where("circle_id IN ? AND is_deleted = ?", circleIDs, false).
		Group("circle_id").
		Scan(&rows)
	for _, row := range rows {
		m[row.CircleId] = row.Cnt
	}
	return m
}
