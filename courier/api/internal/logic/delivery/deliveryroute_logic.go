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

type DeliveryRouteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeliveryRouteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeliveryRouteLogic {
	return &DeliveryRouteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeliveryRouteLogic) DeliveryRoute(req *types.DeliveryRouteReq) (*types.DeliveryRouteResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.DeliveryRpc.RouteDelivery(l.ctx, &deliveryclient.RouteDeliveryReq{
		CourierId: courierId,
		OrderNos:  req.OrderNos,
	})
	if err != nil {
		l.Errorf("DeliveryRpc.RouteDelivery error: %v", err)
		return nil, err
	}

	stops := make([]types.RouteStop, 0, len(resp.Stops))
	for _, s := range resp.Stops {
		stops = append(stops, types.RouteStop{
			OrderNo:  s.OrderNo,
			Address:  s.Address,
			Lng:      s.Lng,
			Lat:      s.Lat,
			Sequence: s.Sequence,
		})
	}

	return &types.DeliveryRouteResp{
		Stops:         stops,
		TotalDistance:  resp.TotalDistance,
	}, nil
}
