package logic

import (
	"context"
	"demo/cabinet-api/internal/svc"
	"demo/cabinet-api/internal/types"
	"demo/package-rpc/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserPackagesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserPackagesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserPackagesLogic {
	return &UserPackagesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserPackagesLogic) UserPackages() (resp *types.ListPackagesResp, err error) {
	phone := l.ctx.Value("phone").(string)
	r, err := l.svcCtx.PackageClient.ListByUser(l.ctx, &pb.ListByUserReq{
		Phone: phone,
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
