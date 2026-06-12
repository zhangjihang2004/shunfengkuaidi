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

type StatHistoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewStatHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StatHistoryLogic {
	return &StatHistoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *StatHistoryLogic) StatHistory(req *types.StatHistoryReq) (*types.StatHistoryResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.StatRpc.HistoryStat(l.ctx, &statclient.HistoryStatReq{
		CourierId: courierId,
		Days:      req.Days,
	})
	if err != nil {
		l.Errorf("StatRpc.HistoryStat error: %v", err)
		return nil, err
	}

	items := make([]types.HistoryDayItem, 0, len(resp.Days))
	for _, d := range resp.Days {
		items = append(items, types.HistoryDayItem{
			Date:         d.Date,
			PickupCount:  d.PickupCount,
			DeliverCount: d.DeliverCount,
		})
	}

	return &types.StatHistoryResp{Days: items}, nil
}
