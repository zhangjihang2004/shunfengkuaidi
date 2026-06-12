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

type DeliveryScanLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeliveryScanLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeliveryScanLogic {
	return &DeliveryScanLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeliveryScanLogic) DeliveryScan(req *types.DeliveryScanReq) (*types.DeliveryScanResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.DeliveryRpc.ScanDelivery(l.ctx, &deliveryclient.ScanDeliveryReq{
		OrderNo:   req.OrderNo,
		PhotoUrl:  req.PhotoUrl,
		CourierId: courierId,
	})
	if err != nil {
		l.Errorf("DeliveryRpc.ScanDelivery error: %v", err)
		return nil, err
	}

	return &types.DeliveryScanResp{OrderNo: resp.OrderNo}, nil
}
