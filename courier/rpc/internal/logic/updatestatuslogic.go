package logic

import (
	"context"
	"errors"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/courier"
)

type UpdateStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateStatusLogic {
	return &UpdateStatusLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdateStatusLogic) UpdateStatus(in *courier.UpdateStatusReq) (*courier.UpdateStatusResp, error) {
	if in.Status != 0 && in.Status != 1 {
		return nil, errors.New("status 只能是 0 或 1")
	}
	if in.CourierId <= 0 {
		return nil, errors.New("courierId 非法")
	}

	c, err := l.svcCtx.CourierModel.FindOne(l.ctx, in.CourierId)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, errors.New("快递员不存在")
		}
		l.Errorf("FindOne error: %v", err)
		return nil, errors.New("查询失败")
	}

	if c.OnlineStatus == in.Status {
		return &courier.UpdateStatusResp{
			Status:    c.OnlineStatus,
			UpdatedAt: time.Now().Unix(),
		}, nil
	}

	if err := l.svcCtx.CourierModel.UpdateOnlineStatus(l.ctx, in.CourierId, in.Status); err != nil {
		l.Errorf("UpdateOnlineStatus error: %v", err)
		return nil, errors.New("更新状态失败")
	}

	return &courier.UpdateStatusResp{
		Status:    in.Status,
		UpdatedAt: time.Now().Unix(),
	}, nil
}
