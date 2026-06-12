package logic

import (
	"context"
	"errors"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/delivery"

	"github.com/zeromicro/go-zero/core/logx"
)

type DetailDeliveryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDetailDeliveryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DetailDeliveryLogic {
	return &DetailDeliveryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *DetailDeliveryLogic) DetailDelivery(in *delivery.DetailDeliveryReq) (*delivery.DetailDeliveryResp, error) {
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

	if o.CourierId != in.CourierId && o.DeliverCourierId != in.CourierId {
		return nil, errors.New("该订单不属于当前快递员")
	}

	trackings, err := l.svcCtx.DeliveryTrackingModel.FindByOrderNo(l.ctx, in.OrderNo)
	if err != nil {
		l.Errorf("FindByOrderNo error: %v", err)
		return nil, errors.New("查询轨迹失败")
	}

	events := make([]*delivery.TrackingEvent, 0, len(trackings))
	for _, t := range trackings {
		events = append(events, &delivery.TrackingEvent{
			Id:          t.Id,
			Status:      t.Status,
			Description: t.Description,
			OperatedBy:  t.Operator,
			PhotoUrl:    t.PhotoUrl,
			CreatedAt:   t.CreatedAt.Unix(),
		})
	}

	var deliveredAt int64
	if o.DeliveredAt.Valid {
		deliveredAt = o.DeliveredAt.Time.Unix()
	}

	return &delivery.DetailDeliveryResp{
		Id:              o.Id,
		OrderNo:         o.OrderNo,
		ReceiverName:    o.ReceiverName,
		ReceiverPhone:   o.ReceiverPhone,
		ReceiverAddress: o.ReceiverAddress,
		ItemName:        o.ItemName,
		ItemWeight:      o.ItemWeight,
		TrackingNo:      o.TrackingNo,
		DeliverStatus:   o.DeliverStatus,
		RecipientName:   o.RecipientName,
		DeliverPhoto:    o.DeliverPhoto,
		CabinetId:       o.CabinetId,
		CabinetSlotId:   o.CabinetSlotId,
		ExceptionType:   o.DeliverExceptionType,
		ExceptionRemark: o.DeliverExceptionRemark,
		DeliveredAt:     deliveredAt,
		CreatedAt:       o.CreatedAt.Unix(),
		Trackings:       events,
	}, nil
}
