package logic

import (
	"context"
	"demo/cabinet-rpc/internal/svc"
	"demo/cabinet-rpc/cabinet"

	"github.com/zeromicro/go-zero/core/logx"
)

type AllocateBoxLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAllocateBoxLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AllocateBoxLogic {
	return &AllocateBoxLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AllocateBoxLogic) AllocateBox(in *cabinet.AllocateReq) (*cabinet.BoxResp, error) {
	success, err := l.svcCtx.CabinetModel.AllocateBox(in.BoxId)
	if err != nil {
		return nil, err
	}

	if !success {
		return &cabinet.BoxResp{Success: false}, nil
	}

	b, err := l.svcCtx.CabinetModel.FindBoxOne(in.BoxId)
	if err != nil {
		return nil, err
	}

	return &cabinet.BoxResp{
		Id:      b.Id,
		BoxNo:   b.BoxNo,
		Size:    int32(b.Size),
		Success: true,
	}, nil
}
