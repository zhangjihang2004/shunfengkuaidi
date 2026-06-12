package logic

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/pickup"
)

type AbnormalPickupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAbnormalPickupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AbnormalPickupLogic {
	return &AbnormalPickupLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AbnormalPickupLogic) AbnormalPickup(in *pickup.AbnormalPickupReq) (*pickup.AbnormalPickupResp, error) {
	if in.OrderNo == "" {
		return nil, errors.New("订单号不能为空")
	}
	if in.ExceptionType < 1 || in.ExceptionType > 4 {
		return nil, errors.New("异常类型非法")
	}
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
	}

	o, err := l.svcCtx.OrderModel.FindOneByOrderNo(l.ctx, in.OrderNo)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, errors.New("订单不存在")
		}
		l.Errorf("FindOneByOrderNo error: %v", err)
		return nil, errors.New("查询订单失败")
	}

	if o.CourierId != in.CourierId {
		return nil, errors.New("该订单不属于当前快递员")
	}
	if o.PickupStatus != model.PickupStatusPending {
		return nil, errors.New("订单状态异常，无法标记异常")
	}

	if err := l.svcCtx.OrderModel.UpdateAbnormal(l.ctx, in.OrderNo, in.ExceptionType, in.Remark); err != nil {
		l.Errorf("UpdateAbnormal error: %v", err)
		return nil, errors.New("标记异常失败")
	}

	return &pickup.AbnormalPickupResp{
		OrderNo: in.OrderNo,
	}, nil
}
