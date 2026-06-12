package delivery

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/api/internal/middleware"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
	"sfexpress/courier/rpc/deliveryclient"
)

type DeliveryDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeliveryDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeliveryDetailLogic {
	return &DeliveryDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeliveryDetailLogic) DeliveryDetail(req *types.DeliveryDetailReq) (*types.DeliveryDetailResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.DeliveryRpc.DetailDelivery(l.ctx, &deliveryclient.DetailDeliveryReq{
		OrderNo:   req.OrderNo,
		CourierId: courierId,
	})
	if err != nil {
		l.Errorf("DeliveryRpc.DetailDelivery error: %v", err)
		return nil, err
	}

	trackings := make([]types.TrackingEvent, 0, len(resp.Trackings))
	for _, t := range resp.Trackings {
		trackings = append(trackings, types.TrackingEvent{
			Id:          t.Id,
			Status:      t.Status,
			Description: t.Description,
			Operator:    t.OperatedBy,
			PhotoUrl:    t.PhotoUrl,
			CreatedAt:   t.CreatedAt,
		})
	}

	return &types.DeliveryDetailResp{
		Id:              resp.Id,
		OrderNo:         resp.OrderNo,
		ReceiverName:    resp.ReceiverName,
		ReceiverPhone:   resp.ReceiverPhone,
		ReceiverAddress: resp.ReceiverAddress,
		ItemName:        resp.ItemName,
		ItemWeight:      resp.ItemWeight,
		TrackingNo:      resp.TrackingNo,
		DeliverStatus:   resp.DeliverStatus,
		RecipientName:   resp.RecipientName,
		DeliverPhoto:    resp.DeliverPhoto,
		CabinetId:       resp.CabinetId,
		CabinetSlotId:   resp.CabinetSlotId,
		ExceptionType:   resp.ExceptionType,
		ExceptionRemark: resp.ExceptionRemark,
		DeliveredAt:     resp.DeliveredAt,
		CreatedAt:       resp.CreatedAt,
		Trackings:       trackings,
	}, nil
}
