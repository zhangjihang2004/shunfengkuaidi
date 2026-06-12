package logic

import (
	"context"
	"errors"

	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/delivery"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListDeliveryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListDeliveryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListDeliveryLogic {
	return &ListDeliveryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListDeliveryLogic) ListDelivery(in *delivery.ListDeliveryReq) (*delivery.ListDeliveryResp, error) {
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
	}
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.PageSize <= 0 || in.PageSize > 50 {
		in.PageSize = 20
	}

	orders, total, err := l.svcCtx.OrderModel.FindListByDeliverCourierId(l.ctx, in.CourierId, in.DeliverStatus, in.Page, in.PageSize)
	if err != nil {
		l.Errorf("FindListByDeliverCourierId error: %v", err)
		return nil, errors.New("查询派件列表失败")
	}

	items := make([]*delivery.DeliveryItem, 0, len(orders))
	for _, o := range orders {
		items = append(items, &delivery.DeliveryItem{
			Id:              o.Id,
			OrderNo:         o.OrderNo,
			ReceiverName:    o.ReceiverName,
			ReceiverPhone:   o.ReceiverPhone,
			ReceiverAddress: o.ReceiverAddress,
			ItemName:        o.ItemName,
			ItemWeight:      o.ItemWeight,
			TrackingNo:      o.TrackingNo,
			DeliverStatus:   o.DeliverStatus,
			ExceptionType:   o.DeliverExceptionType,
			CabinetId:       o.CabinetId,
			CreatedAt:       o.CreatedAt.Unix(),
		})
	}

	return &delivery.ListDeliveryResp{
		Orders: items,
		Total:  total,
	}, nil
}
