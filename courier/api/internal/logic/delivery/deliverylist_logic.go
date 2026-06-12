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

type DeliveryListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeliveryListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeliveryListLogic {
	return &DeliveryListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeliveryListLogic) DeliveryList(req *types.DeliveryListReq) (*types.DeliveryListResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.DeliveryRpc.ListDelivery(l.ctx, &deliveryclient.ListDeliveryReq{
		CourierId:     courierId,
		DeliverStatus: req.DeliverStatus,
		Page:          req.Page,
		PageSize:      req.PageSize,
	})
	if err != nil {
		l.Errorf("DeliveryRpc.ListDelivery error: %v", err)
		return nil, err
	}

	items := make([]types.DeliveryItem, 0, len(resp.Orders))
	for _, o := range resp.Orders {
		items = append(items, types.DeliveryItem{
			Id:              o.Id,
			OrderNo:         o.OrderNo,
			ReceiverName:    o.ReceiverName,
			ReceiverPhone:   o.ReceiverPhone,
			ReceiverAddress: o.ReceiverAddress,
			ItemName:        o.ItemName,
			ItemWeight:      o.ItemWeight,
			TrackingNo:      o.TrackingNo,
			DeliverStatus:   o.DeliverStatus,
			ExceptionType:   o.ExceptionType,
			CabinetId:       o.CabinetId,
			CreatedAt:       o.CreatedAt,
		})
	}

	return &types.DeliveryListResp{
		Orders: items,
		Total:  resp.Total,
	}, nil
}
