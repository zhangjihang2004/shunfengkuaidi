package logic

import (
	"context"
	"demo/cabinet-api/internal/svc"
	"demo/cabinet-api/internal/types"
	"demo/cabinet-rpc/cabinet"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminCreateCabinetLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminCreateCabinetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminCreateCabinetLogic {
	return &AdminCreateCabinetLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminCreateCabinetLogic) AdminCreateCabinet(req *types.CreateCabinetReq) (resp *types.CabinetInfo, err error) {
	r, err := l.svcCtx.CabinetClient.CreateCabinet(l.ctx, &cabinet.CreateCabinetReq{
		Name:    req.Name,
		Address: req.Address,
	})
	if err != nil {
		return nil, err
	}

	return &types.CabinetInfo{
		Id:      r.Id,
		Name:    r.Name,
		Address: r.Address,
		Status:  int(r.Status),
	}, nil
}
