package logic

import (
	"context"
	"demo/cabinet-api/internal/svc"
	"demo/cabinet-api/internal/types"
	"demo/cabinet-rpc/cabinet"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminCabinetStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminCabinetStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminCabinetStatusLogic {
	return &AdminCabinetStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminCabinetStatusLogic) AdminCabinetStatus(id int64) (resp *types.CabinetStatusResp, err error) {
	r, err := l.svcCtx.CabinetClient.CabinetStatus(l.ctx, &cabinet.CabinetStatusReq{
		CabinetId: id,
	})
	if err != nil {
		return nil, err
	}

	return &types.CabinetStatusResp{
		Total:    int(r.Total),
		Free:     int(r.Free),
		Occupied: int(r.Occupied),
	}, nil
}
