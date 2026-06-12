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

type PickupDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPickupDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PickupDetailLogic {
	return &PickupDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PickupDetailLogic) PickupDetail(req *types.PickupDetailReq) (*types.PickupDetailResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.PickupRpc.DetailPickup(l.ctx, &pickupclient.DetailPickupReq{
		OrderNo:   req.OrderNo,
		CourierId: courierId,
	})
	if err != nil {
		l.Errorf("PickupRpc.DetailPickup error: %v", err)
		return nil, err
	}

	return &types.PickupDetailResp{
		Id:              resp.Id,
		OrderNo:         resp.OrderNo,
		SenderName:      resp.SenderName,
		SenderPhone:     resp.SenderPhone,
		SenderAddress:   resp.SenderAddress,
		ReceiverName:    resp.ReceiverName,
		ReceiverPhone:   resp.ReceiverPhone,
		ReceiverAddress: resp.ReceiverAddress,
		ItemName:        resp.ItemName,
		ItemWeight:      resp.ItemWeight,
		ActualWeight:    resp.ActualWeight,
		PickupCode:      resp.PickupCode,
		TrackingNo:      resp.TrackingNo,
		PhotoUrl:        resp.PhotoUrl,
		ExceptionType:   resp.ExceptionType,
		ExceptionRemark: resp.ExceptionRemark,
		PickupStatus:    resp.PickupStatus,
		PickedAt:        resp.PickedAt,
		CreatedAt:       resp.CreatedAt,
	}, nil
}
