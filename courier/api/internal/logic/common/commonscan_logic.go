package common

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/api/internal/middleware"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
	"sfexpress/courier/rpc/commonclient"
)

type CommonScanLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCommonScanLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CommonScanLogic {
	return &CommonScanLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CommonScanLogic) CommonScan(req *types.CommonScanReq) (*types.CommonScanResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.CommonRpc.Scan(l.ctx, &commonclient.ScanReq{
		Content:   req.Content,
		CourierId: courierId,
	})
	if err != nil {
		l.Errorf("CommonRpc.Scan error: %v", err)
		return nil, err
	}

	return &types.CommonScanResp{
		Type:       resp.Type,
		OrderNo:    resp.OrderNo,
		TrackingNo: resp.TrackingNo,
		PickupCode: resp.PickupCode,
	}, nil
}
