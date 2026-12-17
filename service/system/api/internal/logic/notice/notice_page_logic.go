package notice

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/paging"
	"github.com/jiangbyte/light-gozero/common/reqctx"
	noticemodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/notice"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type NoticePageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewNoticePageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *NoticePageLogic {
	return &NoticePageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *NoticePageLogic) NoticePage(req *types.NoticePageReq) (resp *types.NoticePageResp, err error) {
	// 1. 权限与分页
	if err := l.svcCtx.RbacGuard.Require(l.ctx, reqctx.UserId(l.ctx), perm.SystemNoticePage); err != nil {
		return nil, err
	}
	page, pageSize, err := paging.Resolve(req.Current, req.Size)
	if err != nil {
		return nil, err
	}
	// 2. 端侧与可选过滤；side 缺省管理端
	side, err := ParseNoticeSide(req.Side, noticemodel.SideAdmin)
	if err != nil {
		return nil, err
	}
	var typ, status int64
	hasType, hasStatus := false, false
	if req.Type != "" {
		typ, err = ParseNoticeType(req.Type, 0)
		if err != nil {
			return nil, err
		}
		hasType = true
	}
	if req.Status != "" {
		status, err = ParseNoticeStatus(req.Status, 0)
		if err != nil {
			return nil, err
		}
		hasStatus = true
	}
	list, total, err := l.svcCtx.Repo.Notice.Page(
		l.ctx, side, req.Title, typ, status, hasType, hasStatus, paging.Offset(page, pageSize), pageSize,
	)
	if err != nil {
		return nil, err
	}
	items := make([]types.NoticeInfo, 0, len(list))
	for i := range list {
		items = append(items, ToNoticeInfo(&list[i]))
	}
	return &types.NoticePageResp{
		Records: items,
		Current: int64(page),
		Size:    int64(pageSize),
		Total:   total, Pages: paging.Pages(total, pageSize),
	}, nil
}
