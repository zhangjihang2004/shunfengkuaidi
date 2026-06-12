package stat

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/api/internal/middleware"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
	"sfexpress/courier/rpc/statclient"
)

type StatTodayLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewStatTodayLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StatTodayLogic {
	return &StatTodayLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *StatTodayLogic) StatToday(req *types.StatTodayReq) (*types.StatTodayResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.StatRpc.TodayStat(l.ctx, &statclient.TodayStatReq{
		CourierId: courierId,
	})
	if err != nil {
		l.Errorf("StatRpc.TodayStat error: %v", err)
		return nil, err
	}

	return &types.StatTodayResp{
		PendingPickup:   resp.PendingPickup,
		PendingDelivery: resp.PendingDelivery,
		FinishedPickup:  resp.FinishedPickup,
		FinishedDeliver: resp.FinishedDeliver,
		DeliveryRate:    resp.DeliveryRate,
	}, nil
}
