package logic

import (
	"context"
	"demo/cabinet-api/internal/svc"
	"demo/cabinet-api/internal/types"
	"demo/cabinet-rpc/cabinet"

	"github.com/zeromicro/go-zero/core/logx"
)

type CourierBoxesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCourierBoxesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CourierBoxesLogic {
	return &CourierBoxesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CourierBoxesLogic) CourierBoxes(id int64) (resp *types.ListBoxesResp, err error) {
	r, err := l.svcCtx.CabinetClient.ListFreeBoxes(l.ctx, &cabinet.ListFreeBoxesReq{
		CabinetId: id,
	})
	if err != nil {
		return nil, err
	}

	var boxes []types.BoxInfo
	for _, b := range r.Boxes {
		boxes = append(boxes, types.BoxInfo{
			Id:     b.Id,
			BoxNo:  b.BoxNo,
			Size:   int(b.Size),
			Status: int(b.Status),
		})
	}

	return &types.ListBoxesResp{Boxes: boxes}, nil
}
