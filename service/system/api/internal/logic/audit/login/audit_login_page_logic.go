package login

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/paging"
	"github.com/jiangbyte/light-gozero/common/reqctx"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/auditlabel"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type AuditLoginPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAuditLoginPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AuditLoginPageLogic {
	return &AuditLoginPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *AuditLoginPageLogic) AuditLoginPage(req *types.AuditLoginPageReq) (resp *types.AuditLoginPageResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.SystemAuditLoginPage); err != nil {
		return nil, err
	}
	page, pageSize, err := paging.Resolve(req.Current, req.Size)
	if err != nil {
		return nil, err
	}
	list, total, err := l.svcCtx.Repo.Audit.PageLoginLogs(l.ctx, req.Username, req.Result, paging.Offset(page, pageSize), pageSize)
	if err != nil {
		return nil, err
	}
	items := make([]types.AuditLoginItem, 0, len(list))
	for _, row := range list {
		items = append(items, types.AuditLoginItem{
			Id: convert.FormatID(row.Id), UserId: convert.FormatID(row.UserId), Username: row.Username, Ip: row.Ip, UserAgent: row.UserAgent,
			Result: row.Result, ResultName: auditlabel.ResultName(row.Result), Message: row.Message,
			CreatedAt: convert.TimeToString(row.CreatedAt),
		})
	}
	return &types.AuditLoginPageResp{
		Records: items, Current: int64(page), Size: int64(pageSize),
		Total: total, Pages: paging.Pages(total, pageSize),
	}, nil
}
