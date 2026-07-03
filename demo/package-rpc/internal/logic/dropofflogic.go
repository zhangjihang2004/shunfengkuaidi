package logic

import (
	"context"
	"demo/cabinet-rpc/cabinet"
	"demo/common/errorx"
	"demo/model"
	"demo/package-rpc/internal/svc"
	"demo/package-rpc/pb"
	"fmt"
	"math/rand"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

type DropoffLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDropoffLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DropoffLogic {
	return &DropoffLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *DropoffLogic) generatePickupCode() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return fmt.Sprintf("%06d", r.Intn(1000000))
}

func (l *DropoffLogic) Dropoff(in *pb.DropoffReq) (*pb.DropoffResp, error) {
	existPkg, _ := l.svcCtx.PackageModel.FindOneByTrackingNo(in.TrackingNo)
	if existPkg != nil {
		return nil, errorx.CodeTrackingNoExist
	}

	allocateResp, err := l.svcCtx.CabinetClient.AllocateBox(l.ctx, &cabinet.AllocateReq{
		BoxId: in.BoxId,
	})
	if err != nil {
		return nil, err
	}
	if !allocateResp.Success {
		return nil, errorx.CodeBoxOccupied
	}

	var pickupCode string
	var codeExist bool
	for i := 0; i < 3; i++ {
		pickupCode = l.generatePickupCode()
		key := fmt.Sprintf("pickup:%s", pickupCode)
		exist, err := l.svcCtx.RedisClient.Exists(key)
		if err != nil {
			continue
		}
		if !exist {
			_, err := l.svcCtx.PackageModel.FindOneByPickupCode(pickupCode)
			if err != nil {
				codeExist = false
				break
			}
		}
	}
	if codeExist {
		return nil, errorx.CodeInternalError
	}

	pkg := &model.Package{
		TrackingNo: in.TrackingNo,
		CourierId:  in.CourierId,
		UserPhone:  in.UserPhone,
		CabinetId:  in.CabinetId,
		BoxId:      in.BoxId,
		PickupCode: pickupCode,
		Status:     0,
	}

	packageId, err := l.svcCtx.PackageModel.Insert(pkg)
	if err != nil {
		l.svcCtx.CabinetClient.ReleaseBox(l.ctx, &cabinet.ReleaseReq{BoxId: in.BoxId})
		return nil, err
	}

	key := fmt.Sprintf("pickup:%s", pickupCode)
	l.svcCtx.RedisClient.Setex(key, int64(7*24*3600), fmt.Sprintf("%d", packageId))

	return &pb.DropoffResp{
		PackageId:  packageId,
		PickupCode: pickupCode,
	}, nil
}
