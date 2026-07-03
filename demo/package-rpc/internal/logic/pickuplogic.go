package logic

import (
	"context"
	"demo/cabinet-rpc/cabinet"
	"demo/common/errorx"
	"demo/model"
	"demo/package-rpc/internal/svc"
	"demo/package-rpc/pb"
	"fmt"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"
)

type PickupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPickupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PickupLogic {
	return &PickupLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PickupLogic) Pickup(in *pb.PickupReq) (*pb.PickupResp, error) {
	key := fmt.Sprintf("pickup:%s", in.PickupCode)
	packageIdStr, err := l.svcCtx.RedisClient.Get(key)
	if err != nil {
		return nil, err
	}

	var pkg *model.Package
	if packageIdStr != "" {
		packageId, _ := strconv.ParseInt(packageIdStr, 10, 64)
		pkg, err = l.svcCtx.PackageModel.FindOneByPickupCode(in.PickupCode)
		if err != nil {
			return nil, errorx.CodePickupCodeInvalid
		}
		if pkg.Id != packageId {
			pkg = nil
		}
	}

	if pkg == nil {
		pkg, err = l.svcCtx.PackageModel.FindOneByPickupCode(in.PickupCode)
		if err != nil {
			return nil, errorx.CodePickupCodeInvalid
		}
	}

	if pkg.Status == 1 {
		return nil, errorx.CodePackagePicked
	}

	_, err = l.svcCtx.CabinetClient.ReleaseBox(l.ctx, &cabinet.ReleaseReq{
		BoxId: pkg.BoxId,
	})
	if err != nil {
		logx.Errorf("release box failed: %v", err)
	}

	err = l.svcCtx.PackageModel.UpdateStatusToPicked(pkg.Id)
	if err != nil {
		return nil, err
	}

	l.svcCtx.RedisClient.Del(key)

	return &pb.PickupResp{
		Success:    true,
		TrackingNo: pkg.TrackingNo,
	}, nil
}
