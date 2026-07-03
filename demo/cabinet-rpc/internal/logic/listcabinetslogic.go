package logic

import (
	"context"
	"demo/cabinet-rpc/internal/svc"
	"demo/cabinet-rpc/cabinet"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCabinetsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCabinetsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCabinetsLogic {
	return &ListCabinetsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListCabinetsLogic) ListCabinets(in *cabinet.ListReq) (*cabinet.ListCabinetsResp, error) {
	list, err := l.svcCtx.CabinetModel.ListCabinets()
	if err != nil {
		return nil, err
	}

	var resp []*cabinet.CabinetResp
	for _, c := range list {
		resp = append(resp, &cabinet.CabinetResp{
			Id:      c.Id,
			Name:    c.Name,
			Address: c.Address,
			Status:  int32(c.Status),
		})
	}

	return &cabinet.ListCabinetsResp{Cabinets: resp}, nil
}
