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

type PickupPrintLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPickupPrintLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PickupPrintLogic {
	return &PickupPrintLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PickupPrintLogic) PickupPrint(req *types.PickupPrintReq) (*types.PickupPrintResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.PickupRpc.PrintPickup(l.ctx, &pickupclient.PrintPickupReq{
		OrderNo:   req.OrderNo,
		CourierId: courierId,
	})
	if err != nil {
		l.Errorf("PickupRpc.PrintPickup error: %v", err)
		return nil, err
	}

	return &types.PickupPrintResp{
		OrderNo:      resp.OrderNo,
		TrackingNo:   resp.TrackingNo,
		SenderName:   resp.SenderName,
		SenderAddr:   resp.SenderAddr,
		ReceiverName: resp.ReceiverName,
		ReceiverAddr: resp.ReceiverAddr,
		ItemName:     resp.ItemName,
		ActualWeight: resp.ActualWeight,
	}, nil
}
