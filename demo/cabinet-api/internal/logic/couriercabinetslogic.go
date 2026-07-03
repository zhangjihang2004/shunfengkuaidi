package logic

import (
	"context"
	"demo/cabinet-api/internal/svc"
	"demo/cabinet-api/internal/types"
	"demo/cabinet-rpc/cabinet"

	"github.com/zeromicro/go-zero/core/logx"
)

type CourierCabinetsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCourierCabinetsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CourierCabinetsLogic {
	return &CourierCabinetsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CourierCabinetsLogic) CourierCabinets() (resp *types.ListCabinetsResp, err error) {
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
