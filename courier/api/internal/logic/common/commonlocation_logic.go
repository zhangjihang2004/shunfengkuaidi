package common

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/api/internal/middleware"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
	"sfexpress/courier/rpc/commonclient"
)

type CommonLocationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCommonLocationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CommonLocationLogic {
	return &CommonLocationLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CommonLocationLogic) CommonLocation(req *types.CommonLocationReq) (*types.CommonLocationResp, error) {
	courierId, ok := middleware.GetCourierId(l.ctx)
	if !ok {
		return nil, errors.New("未获取到快递员信息")
	}

	resp, err := l.svcCtx.CommonRpc.UploadLocation(l.ctx, &commonclient.LocationReq{
		CourierId: courierId,
		Lng:       req.Lng,
		Lat:       req.Lat,
		Address:   req.Address,
	})
	if err != nil {
		l.Errorf("CommonRpc.UploadLocation error: %v", err)
		return nil, err
	}

	return &types.CommonLocationResp{Id: resp.Id}, nil
}
