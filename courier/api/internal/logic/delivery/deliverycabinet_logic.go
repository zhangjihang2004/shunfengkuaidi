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

type DeliveryCabinetLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeliveryCabinetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeliveryCabinetLogic {
	return &DeliveryCabinetLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeliveryCabinetLogic) DeliveryCabinet(req *types.DeliveryCabinetReq) (*types.DeliveryCabinetResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.DeliveryRpc.CabinetDelivery(l.ctx, &deliveryclient.CabinetDeliveryReq{
		OrderNo:    req.OrderNo,
		CabinetId:  req.CabinetId,
		SlotId:     req.SlotId,
		PickupCode: req.PickupCode,
		CourierId:  courierId,
	})
	if err != nil {
		l.Errorf("DeliveryRpc.CabinetDelivery error: %v", err)
		return nil, err
	}

	return &types.DeliveryCabinetResp{
		OrderNo:    resp.OrderNo,
		PickupCode: resp.PickupCode,
	}, nil
}
