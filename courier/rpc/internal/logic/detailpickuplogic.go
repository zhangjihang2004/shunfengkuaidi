package logic

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/pickup"
)

type DetailPickupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDetailPickupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DetailPickupLogic {
	return &DetailPickupLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *DetailPickupLogic) DetailPickup(in *pickup.DetailPickupReq) (*pickup.DetailPickupResp, error) {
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

	actualWeight := o.ItemWeight
	if o.ActualWeight.Valid {
		actualWeight = o.ActualWeight.Float64
	}

	var pickedAt int64
	if o.PickedAt.Valid {
		pickedAt = o.PickedAt.Time.Unix()
	}

	return &pickup.DetailPickupResp{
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
		ActualWeight:    actualWeight,
		PickupCode:      o.PickupCode,
		TrackingNo:      o.TrackingNo,
		PhotoUrl:        o.PhotoUrl,
		ExceptionType:   o.ExceptionType,
		ExceptionRemark: o.ExceptionRemark,
		PickupStatus:    o.PickupStatus,
		PickedAt:        pickedAt,
		CreatedAt:       o.CreatedAt.Unix(),
	}, nil
}
