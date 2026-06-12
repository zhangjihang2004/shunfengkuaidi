package pickup

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/api/internal/middleware"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
	"sfexpress/courier/rpc/pickupclient"
)

type PickupSmsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPickupSmsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PickupSmsLogic {
	return &PickupSmsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PickupSmsLogic) PickupSms(req *types.PickupSmsReq) (*types.PickupSmsResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.PickupRpc.SendPickupSms(l.ctx, &pickupclient.SendPickupSmsReq{
		OrderNo:   req.OrderNo,
		Phone:     req.Phone,
		CourierId: courierId,
	})
	if err != nil {
		l.Errorf("PickupRpc.SendPickupSms error: %v", err)
		return nil, err
	}

	return &types.PickupSmsResp{
		PickupCode: resp.PickupCode,
	}, nil
}
