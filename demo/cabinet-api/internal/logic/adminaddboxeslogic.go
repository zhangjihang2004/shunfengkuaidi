package logic

import (
	"context"
	"demo/cabinet-api/internal/svc"
	"demo/cabinet-api/internal/types"
	"demo/cabinet-rpc/cabinet"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminAddBoxesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminAddBoxesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminAddBoxesLogic {
	return &AdminAddBoxesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminAddBoxesLogic) AdminAddBoxes(id int64, req *types.AddBoxesReq) (resp *types.BaseResp, err error) {
	var boxes []*cabinet.AddBoxReq
	for _, b := range req.Boxes {
		boxes = append(boxes, &cabinet.AddBoxReq{
			BoxNo: b.BoxNo,
			Size:  int32(b.Size),
		})
	}

	_, err = l.svcCtx.CabinetClient.AddBoxes(l.ctx, &cabinet.AddBoxesReq{
		CabinetId: id,
		Boxes:     boxes,
	})
	if err != nil {
		return nil, err
	}

	return &types.BaseResp{
		Code: 0,
		Msg:  "success",
	}, nil
}
