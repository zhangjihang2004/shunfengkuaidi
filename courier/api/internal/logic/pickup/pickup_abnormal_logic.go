package pickup

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/api/internal/middleware"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
	"sfexpress/courier/rpc/pickupclient"
)

type PickupAbnormalLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPickupAbnormalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PickupAbnormalLogic {
	return &PickupAbnormalLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PickupAbnormalLogic) PickupAbnormal(req *types.PickupAbnormalReq) (*types.PickupAbnormalResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.PickupRpc.AbnormalPickup(l.ctx, &pickupclient.AbnormalPickupReq{
		OrderNo:       req.OrderNo,
		ExceptionType: req.ExceptionType,
		Remark:        req.Remark,
		CourierId:     courierId,
	})
	if err != nil {
		l.Errorf("PickupRpc.AbnormalPickup error: %v", err)
		return nil, err
	}

	return &types.PickupAbnormalResp{
		OrderNo: resp.OrderNo,
	}, nil
}
