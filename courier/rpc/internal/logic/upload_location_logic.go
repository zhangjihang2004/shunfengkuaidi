package logic

import (
	"context"
	"errors"
	"strconv"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/common"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadLocationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUploadLocationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadLocationLogic {
	return &UploadLocationLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UploadLocationLogic) UploadLocation(in *common.LocationReq) (*common.LocationResp, error) {
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
	}
	if in.Lng == "" || in.Lat == "" {
		return nil, errors.New("经纬度不能为空")
	}
	lng, err := strconv.ParseFloat(in.Lng, 64)
	if err != nil || lng < -180 || lng > 180 {
		return nil, errors.New("经度格式不正确")
	}
	lat, err := strconv.ParseFloat(in.Lat, 64)
	if err != nil || lat < -90 || lat > 90 {
		return nil, errors.New("纬度格式不正确")
	}

	id, err := l.svcCtx.CourierLocationModel.Create(l.ctx, &model.CourierLocation{
		CourierId: in.CourierId,
		Lng:       in.Lng,
		Lat:       in.Lat,
		Address:   in.Address,
	})
	if err != nil {
		l.Errorf("Create courier_location error: %v", err)
		return nil, errors.New("保存位置失败")
	}

	return &common.LocationResp{Id: id}, nil
}
