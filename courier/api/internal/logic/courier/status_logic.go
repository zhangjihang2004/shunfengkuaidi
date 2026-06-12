package courier

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/api/internal/middleware"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
	"sfexpress/courier/rpc/courierclient"
)

type StatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StatusLogic {
	return &StatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *StatusLogic) Status(req *types.StatusReq) (*types.StatusResp, error) {
	if req.Status != 0 && req.Status != 1 {
		return nil, errors.New("status 只能是 0 或 1")
	}

	courierId, _ := l.ctx.Value(middleware.CtxCourierId).(int64)
	if courierId <= 0 {
		return nil, errors.New("身份信息缺失")
	}

	resp, err := l.svcCtx.CourierRpc.UpdateStatus(l.ctx, &courierclient.UpdateStatusReq{
		CourierId: courierId,
		Status:    req.Status,
	})
	if err != nil {
		l.Errorf("CourierRpc.UpdateStatus error: %v", err)
		return nil, err
	}

	return &types.StatusResp{
		Status:    resp.Status,
		UpdatedAt: resp.UpdatedAt,
	}, nil
}
