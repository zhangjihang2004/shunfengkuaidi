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

type DeliveryAbnormalLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeliveryAbnormalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeliveryAbnormalLogic {
	return &DeliveryAbnormalLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeliveryAbnormalLogic) DeliveryAbnormal(req *types.DeliveryAbnormalReq) (*types.DeliveryAbnormalResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.DeliveryRpc.AbnormalDelivery(l.ctx, &deliveryclient.AbnormalDeliveryReq{
		OrderNo:       req.OrderNo,
		ExceptionType: req.ExceptionType,
		Remark:        req.Remark,
		CourierId:     courierId,
	})
	if err != nil {
		l.Errorf("DeliveryRpc.AbnormalDelivery error: %v", err)
		return nil, err
	}

	return &types.DeliveryAbnormalResp{OrderNo: resp.OrderNo}, nil
}
