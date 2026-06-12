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

type PickupListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPickupListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PickupListLogic {
	return &PickupListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PickupListLogic) PickupList(req *types.PickupListReq) (*types.PickupListResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.PickupRpc.ListPickup(l.ctx, &pickupclient.ListPickupReq{
		CourierId:    courierId,
		PickupStatus: req.PickupStatus,
		Page:         req.Page,
		PageSize:     req.PageSize,
	})
	if err != nil {
		l.Errorf("PickupRpc.ListPickup error: %v", err)
		return nil, err
	}

	orders := make([]types.OrderItem, 0, len(resp.Orders))
	for _, o := range resp.Orders {
		orders = append(orders, types.OrderItem{
			Id:              o.Id,
			OrderNo:         o.OrderNo,
			SenderName:      o.SenderName,
			SenderPhone:     o.SenderPhone,
			SenderAddress:   o.SenderAddress,
			ReceiverName:    o.ReceiverName,
			ReceiverPhone:   o.ReceiverPhone,
			ReceiverAddress: o.ReceiverAddress,
			ItemName:        o.ItemName,
			ItemWeight:      o.ItemWeight,
			TrackingNo:      o.TrackingNo,
			PickupStatus:    o.PickupStatus,
			ExceptionType:   o.ExceptionType,
			PickupCode:      o.PickupCode,
			CreatedAt:       o.CreatedAt,
		})
	}

	return &types.PickupListResp{
		Orders: orders,
		Total:  resp.Total,
	}, nil
}
