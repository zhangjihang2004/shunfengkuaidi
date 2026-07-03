package logic

import (
	"context"
	"demo/cabinet-rpc/internal/svc"
	"demo/cabinet-rpc/cabinet"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCabinetLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetCabinetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCabinetLogic {
	return &GetCabinetLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetCabinetLogic) GetCabinet(in *cabinet.GetCabinetReq) (*cabinet.CabinetResp, error) {
	c, err := l.svcCtx.CabinetModel.FindCabinetOne(in.Id)
	if err != nil {
		return nil, err
	}

	return &cabinet.CabinetResp{
		Id:      c.Id,
		Name:    c.Name,
		Address: c.Address,
		Status:  int32(c.Status),
	}, nil
}
