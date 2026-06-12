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

type PickupCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPickupCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PickupCreateLogic {
	return &PickupCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PickupCreateLogic) PickupCreate(req *types.PickupCreateReq) (*types.PickupCreateResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.PickupRpc.CreatePickup(l.ctx, &pickupclient.CreatePickupReq{
		SenderName:      req.SenderName,
		SenderPhone:     req.SenderPhone,
		SenderAddress:   req.SenderAddress,
		ReceiverName:    req.ReceiverName,
		ReceiverPhone:   req.ReceiverPhone,
		ReceiverAddress: req.ReceiverAddress,
		ItemName:        req.ItemName,
		ItemWeight:      req.ItemWeight,
		CourierId:       courierId,
	})
	if err != nil {
		l.Errorf("PickupRpc.CreatePickup error: %v", err)
		return nil, err
	}

	return &types.PickupCreateResp{
		OrderNo:    resp.OrderNo,
		PickupCode: resp.PickupCode,
	}, nil
}
