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

type DeliveryCompleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeliveryCompleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeliveryCompleteLogic {
	return &DeliveryCompleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeliveryCompleteLogic) DeliveryComplete(req *types.DeliveryCompleteReq) (*types.DeliveryCompleteResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.DeliveryRpc.CompleteDelivery(l.ctx, &deliveryclient.CompleteDeliveryReq{
		OrderNo:       req.OrderNo,
		RecipientName: req.RecipientName,
		PhotoUrl:      req.PhotoUrl,
		CourierId:     courierId,
	})
	if err != nil {
		l.Errorf("DeliveryRpc.CompleteDelivery error: %v", err)
		return nil, err
	}

	return &types.DeliveryCompleteResp{OrderNo: resp.OrderNo}, nil
}
