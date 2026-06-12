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

type DeliverySmsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeliverySmsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeliverySmsLogic {
	return &DeliverySmsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeliverySmsLogic) DeliverySms(req *types.DeliverySmsReq) (*types.DeliverySmsResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.DeliveryRpc.SendDeliverySms(l.ctx, &deliveryclient.SendDeliverySmsReq{
		OrderNo:   req.OrderNo,
		Phone:     req.Phone,
		CourierId: courierId,
	})
	if err != nil {
		l.Errorf("DeliveryRpc.SendDeliverySms error: %v", err)
		return nil, err
	}

	return &types.DeliverySmsResp{OrderNo: resp.OrderNo}, nil
}
