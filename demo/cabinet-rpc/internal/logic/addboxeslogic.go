package logic

import (
	"context"
	"demo/cabinet-rpc/internal/svc"
	"demo/cabinet-rpc/cabinet"
	"demo/model"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddBoxesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddBoxesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddBoxesLogic {
	return &AddBoxesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AddBoxesLogic) AddBoxes(in *cabinet.AddBoxesReq) (*cabinet.AddBoxesResp, error) {
	var boxes []*model.Box
	for _, b := range in.Boxes {
		boxes = append(boxes, &model.Box{
			CabinetId: in.CabinetId,
			BoxNo:     b.BoxNo,
			Size:      int(b.Size),
			Status:    0,
		})
	}

	err := l.svcCtx.CabinetModel.InsertBoxes(boxes)
	if err != nil {
		return nil, err
	}

	return &cabinet.AddBoxesResp{Success: true}, nil
}
