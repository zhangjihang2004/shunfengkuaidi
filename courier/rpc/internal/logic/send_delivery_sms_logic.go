package logic

import (
	"context"
	"errors"
	"fmt"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/delivery"

	"github.com/zeromicro/go-zero/core/logx"
)



type SendDeliverySmsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSendDeliverySmsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendDeliverySmsLogic {
	return &SendDeliverySmsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SendDeliverySmsLogic) SendDeliverySms(in *delivery.SendDeliverySmsReq) (*delivery.SendDeliverySmsResp, error) {
	if in.OrderNo == "" {
		return nil, errors.New("订单号不能为空")
	}
	if !phoneRe.MatchString(in.Phone) {
		return nil, errors.New("手机号格式不正确")
	}

	o, err := l.svcCtx.OrderModel.FindOneByOrderNo(l.ctx, in.OrderNo)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, errors.New("订单不存在")
		}
		l.Errorf("FindOneByOrderNo error: %v", err)
		return nil, errors.New("查询订单失败")
	}
	if o.DeliverCourierId != in.CourierId {
		return nil, errors.New("该订单不属于当前快递员")
	}

	if l.svcCtx.Redis != nil {
		rateKey := fmt.Sprintf("sms:delivery:%s:%d", in.OrderNo, in.CourierId)
		ok, err := l.svcCtx.Redis.SetnxExCtx(l.ctx, rateKey, "1", 60)
		if err != nil {
			l.Errorf("Redis SetnxEx error: %v", err)
		} else if !ok {
			return nil, errors.New("操作过于频繁，请稍后再试")
		}
	}

	// TODO: 替换为真实短信通道，确认后删除 mock 日志
	l.Infof("[mock-sms] 派送通知 phone=%s orderNo=%s courierId=%d", in.Phone, in.OrderNo, in.CourierId)

	return &delivery.SendDeliverySmsResp{OrderNo: in.OrderNo}, nil
}
