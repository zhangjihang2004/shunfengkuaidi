package logic

import (
	"context"
	"demo/package-rpc/internal/svc"
	"demo/package-rpc/pb"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListByCourierLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListByCourierLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListByCourierLogic {
	return &ListByCourierLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListByCourierLogic) ListByCourier(in *pb.ListByCourierReq) (*pb.ListResp, error) {
	list, err := l.svcCtx.PackageModel.ListByCourierId(in.CourierId)
	if err != nil {
		return nil, err
	}

	var resp []*pb.PackageInfo
	for _, pkg := range list {
		pickedAt := ""
		if pkg.PickedAt != nil {
			pickedAt = pkg.PickedAt.Format(time.RFC3339)
		}
		resp = append(resp, &pb.PackageInfo{
			Id:          pkg.Id,
			TrackingNo:  pkg.TrackingNo,
			CourierId:   pkg.CourierId,
			UserPhone:   pkg.UserPhone,
			CabinetId:   pkg.CabinetId,
			BoxId:       pkg.BoxId,
			PickupCode:  pkg.PickupCode,
			Status:      int32(pkg.Status),
			StoredAt:    pkg.StoredAt.Format(time.RFC3339),
			PickedAt:    pickedAt,
		})
	}

	return &pb.ListResp{Packages: resp}, nil
}
