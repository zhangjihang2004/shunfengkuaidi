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

type PickupScanLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPickupScanLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PickupScanLogic {
	return &PickupScanLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PickupScanLogic) PickupScan(req *types.PickupScanReq) (*types.PickupScanResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.PickupRpc.ScanPickup(l.ctx, &pickupclient.ScanPickupReq{
		OrderNo:      req.OrderNo,
		PickupCode:   req.PickupCode,
		ActualWeight: req.ActualWeight,
		PhotoUrl:     req.PhotoUrl,
		CourierId:    courierId,
	})
	if err != nil {
		l.Errorf("PickupRpc.ScanPickup error: %v", err)
		return nil, err
	}

	return &types.PickupScanResp{
		TrackingNo: resp.TrackingNo,
		OrderNo:    resp.OrderNo,
	}, nil
}
