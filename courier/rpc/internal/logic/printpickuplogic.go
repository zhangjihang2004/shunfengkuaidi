package logic

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/pickup"
)

type PrintPickupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPrintPickupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PrintPickupLogic {
	return &PrintPickupLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PrintPickupLogic) PrintPickup(in *pickup.PrintPickupReq) (*pickup.PrintPickupResp, error) {
	if in.OrderNo == "" {
		return nil, errors.New("订单号不能为空")
	}
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
	}

	o, err := l.svcCtx.OrderModel.FindOneByOrderNo(l.ctx, in.OrderNo)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, errors.New("订单不存在")
		}
		l.Errorf("FindOneByOrderNo error: %v", err)
		return nil, errors.New("查询订单失败")
	}

	if o.CourierId != in.CourierId {
		return nil, errors.New("该订单不属于当前快递员")
	}

	if o.PickupStatus != model.PickupStatusPicked {
		return nil, errors.New("订单尚未揽收，无法打印面单")
	}

	actualWeight := o.ItemWeight
	if o.ActualWeight.Valid {
		actualWeight = o.ActualWeight.Float64
	}

	return &pickup.PrintPickupResp{
		OrderNo:      o.OrderNo,
		TrackingNo:   o.TrackingNo,
		SenderName:   o.SenderName,
		SenderAddr:   o.SenderAddress,
		ReceiverName: o.ReceiverName,
		ReceiverAddr: o.ReceiverAddress,
		ItemName:     o.ItemName,
		ActualWeight: actualWeight,
	}, nil
}
