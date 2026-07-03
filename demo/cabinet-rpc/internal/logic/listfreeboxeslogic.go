package logic

import (
	"context"
	"demo/cabinet-rpc/internal/svc"
	"demo/cabinet-rpc/cabinet"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListFreeBoxesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListFreeBoxesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListFreeBoxesLogic {
	return &ListFreeBoxesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListFreeBoxesLogic) ListFreeBoxes(in *cabinet.ListFreeBoxesReq) (*cabinet.ListBoxesResp, error) {
	list, err := l.svcCtx.CabinetModel.ListFreeBoxes(in.CabinetId)
	if err != nil {
		return nil, err
	}

	var resp []*cabinet.BoxInfo
	for _, b := range list {
		resp = append(resp, &cabinet.BoxInfo{
			Id:        b.Id,
			CabinetId: b.CabinetId,
			BoxNo:     b.BoxNo,
			Size:      int32(b.Size),
			Status:    int32(b.Status),
		})
	}

	return &cabinet.ListBoxesResp{Boxes: resp}, nil
}
