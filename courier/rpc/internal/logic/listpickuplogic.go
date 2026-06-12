package logic

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/pickup"
)

type ListPickupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListPickupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPickupLogic {
	return &ListPickupLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListPickupLogic) ListPickup(in *pickup.ListPickupReq) (*pickup.ListPickupResp, error) {
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
	}
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.PageSize <= 0 || in.PageSize > 50 {
		in.PageSize = 20
	}

	orders, total, err := l.svcCtx.OrderModel.FindListByCourierId(
		l.ctx, in.CourierId, in.PickupStatus, in.Page, in.PageSize)
	if err != nil {
		l.Errorf("FindListByCourierId error: %v", err)
		return nil, errors.New("查询失败")
	}

	items := make([]*pickup.OrderItem, 0, len(orders))
	for _, o := range orders {
		items = append(items, &pickup.OrderItem{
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
			CreatedAt:       o.CreatedAt.Unix(),
		})
	}

	return &pickup.ListPickupResp{
		Orders: items,
		Total:  total,
	}, nil
}
