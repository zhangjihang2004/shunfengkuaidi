package logic

import (
	"context"
	"demo/cabinet-api/internal/svc"
	"demo/cabinet-api/internal/types"
	"demo/package-rpc/pb"

	"github.com/zeromicro/go-zero/core/logx"
)

type CourierDropoffLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCourierDropoffLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CourierDropoffLogic {
	return &CourierDropoffLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CourierDropoffLogic) CourierDropoff(req *types.DropoffReq) (resp *types.DropoffResp, err error) {
	courierId := l.ctx.Value("userId").(int64)
	r, err := l.svcCtx.PackageClient.Dropoff(l.ctx, &pb.DropoffReq{
		TrackingNo: req.TrackingNo,
		CourierId:  courierId,
		UserPhone:  req.UserPhone,
		CabinetId:  req.CabinetId,
		BoxId:      req.BoxId,
	})
	if err != nil {
		return nil, err
	}

	return &types.DropoffResp{
		PackageId:  r.PackageId,
		PickupCode: r.PickupCode,
	}, nil
}
