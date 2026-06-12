package logic

import (
	"context"
	"errors"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/pickup"
)

type SendPickupSmsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSendPickupSmsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendPickupSmsLogic {
	return &SendPickupSmsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SendPickupSmsLogic) SendPickupSms(in *pickup.SendPickupSmsReq) (*pickup.SendPickupSmsResp, error) {
	if in.OrderNo == "" {
		return nil, errors.New("订单号不能为空")
	}
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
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
	if o.CourierId != in.CourierId {
		return nil, errors.New("该订单不属于当前快递员")
	}

	// 频控：原子 SET NX EX，60s 内不能重发
	if l.svcCtx.Redis != nil {
		limitKey := fmt.Sprintf("sms:limit:pickup:%s", in.Phone)
		ok, err := l.svcCtx.Redis.SetnxExCtx(l.ctx, limitKey, "1", 60)
		if err != nil {
			l.Errorf("redis setnx limit error: %v", err)
			return nil, errors.New("发送失败")
		}
		if !ok {
			return nil, errors.New("操作太频繁，请稍后再试")
		}
	}

	// TODO: 替换为真实短信通道，确认后删除 mock 日志
	l.Infof("[mock-sms] 取件码重发 phone=%s orderNo=%s code=%s", in.Phone, in.OrderNo, o.PickupCode)

	return &pickup.SendPickupSmsResp{
		PickupCode: o.PickupCode,
	}, nil
}
