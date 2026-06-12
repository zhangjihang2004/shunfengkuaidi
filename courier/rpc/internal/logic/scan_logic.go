package logic

import (
	"context"
	"errors"
	"regexp"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/common"

	"github.com/zeromicro/go-zero/core/logx"
)

var (
	reTrackingNo = regexp.MustCompile(`^SF`)
	rePickupCode = regexp.MustCompile(`^\d{6}$`)
)

type ScanLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewScanLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ScanLogic {
	return &ScanLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ScanLogic) Scan(in *common.ScanReq) (*common.ScanResp, error) {
	if in.Content == "" {
		return nil, errors.New("扫码内容不能为空")
	}
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
	}

	content := in.Content

	switch {
	case reTrackingNo.MatchString(content):
		return l.scanByTrackingNo(in.CourierId, content)
	case rePickupCode.MatchString(content):
		return l.scanByPickupCode(in.CourierId, content)
	default:
		return &common.ScanResp{
			Type: "unknown",
		}, nil
	}
}

func (l *ScanLogic) scanByTrackingNo(courierId int64, trackingNo string) (*common.ScanResp, error) {
	o, err := l.svcCtx.OrderModel.FindOneByTrackingNo(l.ctx, trackingNo)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, errors.New("未找到对应运单")
		}
		l.Errorf("FindOneByTrackingNo error: %v", err)
		return nil, errors.New("查询订单失败")
	}

	if o.CourierId != courierId && o.DeliverCourierId != courierId {
		return nil, errors.New("该订单不属于当前快递员")
	}

	return &common.ScanResp{
		Type:       "tracking_no",
		OrderNo:    o.OrderNo,
		TrackingNo: trackingNo,
	}, nil
}

func (l *ScanLogic) scanByPickupCode(courierId int64, pickupCode string) (*common.ScanResp, error) {
	o, err := l.svcCtx.OrderModel.FindOneByPickupCode(l.ctx, pickupCode)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, errors.New("未找到对应取件码")
		}
		l.Errorf("FindOneByPickupCode error: %v", err)
		return nil, errors.New("查询订单失败")
	}

	if o.CourierId != courierId && o.DeliverCourierId != courierId {
		return nil, errors.New("该订单不属于当前快递员")
	}

	return &common.ScanResp{
		Type:       "pickup_code",
		OrderNo:    o.OrderNo,
		PickupCode: pickupCode,
	}, nil
}
