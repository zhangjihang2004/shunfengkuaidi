package logic

import (
	"context"
	"demo/cabinet-rpc/internal/svc"
	"demo/cabinet-rpc/cabinet"
	"demo/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateCabinetLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateCabinetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCabinetLogic {
	return &CreateCabinetLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreateCabinetLogic) CreateCabinet(in *cabinet.CreateCabinetReq) (*cabinet.CabinetResp, error) {
	c := &model.Cabinet{
		Name:    in.Name,
		Address: in.Address,
		Status:  1,
	}

	id, err := l.svcCtx.CabinetModel.InsertCabinet(c)
	if err != nil {
		return nil, err
	}

	return &cabinet.CabinetResp{
		Id:      id,
		Name:    in.Name,
		Address: in.Address,
		Status:  1,
	}, nil
}
