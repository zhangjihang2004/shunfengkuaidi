package logic

import (
	"context"
	"demo/cabinet-rpc/internal/svc"
	"demo/cabinet-rpc/cabinet"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReleaseBoxLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewReleaseBoxLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReleaseBoxLogic {
	return &ReleaseBoxLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ReleaseBoxLogic) ReleaseBox(in *cabinet.ReleaseReq) (*cabinet.Empty, error) {
	err := l.svcCtx.CabinetModel.ReleaseBox(in.BoxId)
	if err != nil {
		return nil, err
	}
	return &cabinet.Empty{}, nil
}
