package logic

import (
	"context"
	"demo/package-rpc/internal/svc"
	"demo/package-rpc/pb"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListByUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListByUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListByUserLogic {
	return &ListByUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListByUserLogic) ListByUser(in *pb.ListByUserReq) (*pb.ListResp, error) {
	list, err := l.svcCtx.PackageModel.ListByUserPhone(in.Phone)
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
