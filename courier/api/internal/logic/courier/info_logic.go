package courier

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/api/internal/middleware"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
	"sfexpress/courier/rpc/courierclient"
)

type InfoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InfoLogic {
	return &InfoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *InfoLogic) Info(_ *types.InfoReq) (*types.InfoResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("身份信息缺失")
	}

	resp, err := l.svcCtx.CourierRpc.GetInfo(l.ctx, &courierclient.GetInfoReq{
		CourierId: courierId,
	})
	if err != nil {
		l.Errorf("CourierRpc.GetInfo error: %v", err)
		return nil, err
	}

	ci := resp.CourierInfo
	stat := resp.TodayStat
	if ci == nil || stat == nil {
		return nil, errors.New("RPC 返回空")
	}

	return &types.InfoResp{
		CourierInfo: types.CourierInfo{
			CourierId:    ci.CourierId,
			Name:         ci.Name,
			Phone:        ci.Phone,
			Avatar:       ci.Avatar,
			Outlet:       ci.Outlet,
			OutletId:     ci.OutletId,
			OnlineStatus: ci.OnlineStatus,
			Role:         ci.Role,
		},
		TodayStat: types.TodayTaskStat{
			PendingPickup:   stat.PendingPickup,
			PendingDelivery: stat.PendingDelivery,
			FinishedPickup:  stat.FinishedPickup,
			FinishedDeliver: stat.FinishedDeliver,
		},
	}, nil
}
