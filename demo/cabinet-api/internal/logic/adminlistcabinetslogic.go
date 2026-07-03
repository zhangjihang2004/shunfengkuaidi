package logic

import (
	"context"
	"demo/cabinet-api/internal/svc"
	"demo/cabinet-api/internal/types"
	"demo/cabinet-rpc/cabinet"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminListCabinetsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminListCabinetsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminListCabinetsLogic {
	return &AdminListCabinetsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminListCabinetsLogic) AdminListCabinets() (resp *types.ListCabinetsResp, err error) {
	r, err := l.svcCtx.CabinetClient.ListCabinets(l.ctx, &cabinet.ListReq{})
	if err != nil {
		return nil, err
	}

	var cabinets []types.CabinetInfo
	for _, c := range r.Cabinets {
		cabinets = append(cabinets, types.CabinetInfo{
			Id:      c.Id,
			Name:    c.Name,
			Address: c.Address,
			Status:  int(c.Status),
		})
	}

	return &types.ListCabinetsResp{Cabinets: cabinets}, nil
}
