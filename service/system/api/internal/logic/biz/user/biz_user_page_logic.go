package user

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/paging"
	"github.com/jiangbyte/light-gozero/common/reqctx"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type BizUserPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizUserPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizUserPageLogic {
	return &BizUserPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizUserPageLogic) BizUserPage(req *types.BizUserPageReq) (resp *types.BizUserPageResp, err error) {
	uid := reqctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizUserPage); err != nil {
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
	list, total, err := l.svcCtx.Repo.BizUser.Page(
		l.ctx, req.Username, status, hasStatus, paging.Offset(page, pageSize), pageSize,
	)
	if err != nil {
		return nil, err
	}
	items := make([]types.BizUserItem, 0, len(list))
	for i := range list {
		items = append(items, *toBizUserItem(&list[i]))
	}
	return &types.BizUserPageResp{
		Records: items, Current: int64(page),
		Size: int64(pageSize), Total: total, Pages: paging.Pages(total, pageSize),
	}, nil
}
