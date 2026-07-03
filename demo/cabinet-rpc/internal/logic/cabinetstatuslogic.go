package logic

import (
	"context"
	"demo/cabinet-rpc/internal/svc"
	"demo/cabinet-rpc/cabinet"

	"github.com/zeromicro/go-zero/core/logx"
)

type CabinetStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCabinetStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CabinetStatusLogic {
	return &CabinetStatusLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CabinetStatusLogic) CabinetStatus(in *cabinet.CabinetStatusReq) (*cabinet.CabinetStatusResp, error) {
	total, free, occupied, err := l.svcCtx.CabinetModel.GetCabinetStatus(in.CabinetId)
	if err != nil {
		return nil, err
	}

	return &cabinet.CabinetStatusResp{
		Total:    int32(total),
		Free:     int32(free),
		Occupied: int32(occupied),
	}, nil
}
