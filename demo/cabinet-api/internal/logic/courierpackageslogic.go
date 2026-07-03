package logic

import (
	"context"
	"demo/cabinet-api/internal/svc"
	"demo/cabinet-api/internal/types"
	"demo/package-rpc/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type CourierPackagesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCourierPackagesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CourierPackagesLogic {
	return &CourierPackagesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CourierPackagesLogic) CourierPackages() (resp *types.ListPackagesResp, err error) {
	courierId := l.ctx.Value("userId").(int64)
	r, err := l.svcCtx.PackageClient.ListByCourier(l.ctx, &pb.ListByCourierReq{
		CourierId: courierId,
	})
	if err != nil {
		return nil, err
	}

	var packages []types.PackageInfo
	for _, p := range r.Packages {
		packages = append(packages, types.PackageInfo{
			Id:          p.Id,
			TrackingNo:  p.TrackingNo,
			UserPhone:   p.UserPhone,
			CabinetId:   p.CabinetId,
			BoxId:       p.BoxId,
			PickupCode:  p.PickupCode,
			Status:      int(p.Status),
			StoredAt:    p.StoredAt,
			PickedAt:    p.PickedAt,
		})
	}

	return &types.ListPackagesResp{Packages: packages}, nil
}
