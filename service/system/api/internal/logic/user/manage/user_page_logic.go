package manage

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/paging"
	"github.com/jiangbyte/light-gozero/common/reqctx"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/datascope"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type UserPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserPageLogic {
	return &UserPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UserPageLogic) UserPage(req *types.UserPageReq) (resp *types.UserPageResp, err error) {
	uid := reqctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.SystemUserPage); err != nil {
		return nil, err
	}
	page, pageSize, err := paging.Resolve(req.Current, req.Size)
	if err != nil {
		return nil, err
	}
	var status int64
	hasStatus := false
	if req.Status != "" {
		status, err = convert.Int64FromString(req.Status)
		if err != nil {
			return nil, err
		}
		hasStatus = true
	}

	// 1. 解析数据范围并与请求 org_id 求交
	scope, err := l.svcCtx.RbacGuard.ResolveDataScope(l.ctx, uid)
	if err != nil {
		return nil, err
	}
	scopeOrgIdStrs, selfUserIdStr, empty := datascope.ForUserPage(scope, uid, req.OrgId)
	if empty {
		return &types.UserPageResp{
			Records: []types.UserItem{}, Current: int64(page),
			Size: int64(pageSize), Total: 0, Pages: 0}, nil
	}
	scopeOrgIds, _ := convert.ParseIDs(scopeOrgIdStrs)
	selfUserId, _ := convert.ParseID(selfUserIdStr)
	filterOrgId, _ := convert.ParseID(req.OrgId)
	if scope != nil && !scope.All && !scope.SelfOnly {
		// 已在 scopeOrgIds 中求交，避免重复 org_id= 与 IN 冲突放大
		filterOrgId = 0
	}

	list, total, err := l.svcCtx.Repo.User.Page(l.ctx, req.Username, filterOrgId, status, hasStatus, scopeOrgIds, selfUserId, paging.Offset(page, pageSize), pageSize)
	if err != nil {
		return nil, err
	}
	items := make([]types.UserItem, 0, len(list))
	for i := range list {
		items = append(items, *toUserItem(&list[i], nil))
	}
	return &types.UserPageResp{
		Records: items, Current: int64(page), Size: int64(pageSize), Total: total, Pages: paging.Pages(total, pageSize),
	}, nil
}
