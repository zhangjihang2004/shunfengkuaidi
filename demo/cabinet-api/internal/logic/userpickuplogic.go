package logic

import (
	"context"
	"demo/cabinet-api/internal/svc"
	"demo/cabinet-api/internal/types"
	"demo/package-rpc/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserPickupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserPickupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserPickupLogic {
	return &UserPickupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserPickupLogic) UserPickup(req *types.PickupReq) (resp *types.PickupResp, err error) {
	r, err := l.svcCtx.PackageClient.Pickup(l.ctx, &pb.PickupReq{
		PickupCode: req.PickupCode,
	})
	if err != nil {
		return nil, err
	}

	return &types.PickupResp{
		Success:    r.Success,
		TrackingNo: r.TrackingNo,
	}, nil
}
