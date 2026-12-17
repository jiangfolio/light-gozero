package manage

import (
	"context"
	rolelogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/role"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/paging"
	"github.com/jiangbyte/light-gozero/common/reqctx"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type RolePageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRolePageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RolePageLogic {
	return &RolePageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *RolePageLogic) RolePage(req *types.RolePageReq) (resp *types.RolePageResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.SystemRolePage); err != nil {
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
	list, total, err := l.svcCtx.Repo.Role.Page(l.ctx, req.Name, req.Code, status, hasStatus, paging.Offset(page, pageSize), pageSize)
	if err != nil {
		return nil, err
	}
	// 批量加载指定部门，禁止按行查询
	roleIds := make([]uint64, 0, len(list))
	for i := range list {
		roleIds = append(roleIds, list[i].Id)
	}
	orgMap, err := l.svcCtx.Repo.Role.ListOrgIdsByRoleIds(l.ctx, roleIds)
	if err != nil {
		return nil, err
	}
	items := make([]types.RoleItem, 0, len(list))
	for i := range list {
		items = append(items, *rolelogic.ToRoleItem(&list[i], orgMap[list[i].Id], nil))
	}
	return &types.RolePageResp{
		Records: items, Current: int64(page), Size: int64(pageSize), Total: total, Pages: paging.Pages(total, pageSize),
	}, nil
}
