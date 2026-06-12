package logic

import (
	"context"
	"errors"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/pickup"
)

type CreatePickupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreatePickupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePickupLogic {
	return &CreatePickupLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreatePickupLogic) CreatePickup(in *pickup.CreatePickupReq) (*pickup.CreatePickupResp, error) {
	if in.SenderName == "" || in.SenderPhone == "" || in.SenderAddress == "" {
		return nil, errors.New("寄件人信息不完整")
	}
	if in.ReceiverName == "" || in.ReceiverPhone == "" || in.ReceiverAddress == "" {
		return nil, errors.New("收件人信息不完整")
	}
	if !phoneRe.MatchString(in.SenderPhone) {
		return nil, errors.New("寄件人手机号格式不正确")
	}
	if !phoneRe.MatchString(in.ReceiverPhone) {
		return nil, errors.New("收件人手机号格式不正确")
	}
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
	}
	if in.ItemWeight <= 0 {
		return nil, errors.New("物品重量必须大于0")
	}

	orderNo := model.GenOrderNo()
	pickupCode := model.GenPickupCode()

	o := &model.Order{
		OrderNo:         orderNo,
		SenderName:      in.SenderName,
		SenderPhone:     in.SenderPhone,
		SenderAddress:   in.SenderAddress,
		ReceiverName:    in.ReceiverName,
		ReceiverPhone:   in.ReceiverPhone,
		ReceiverAddress: in.ReceiverAddress,
		ItemName:        in.ItemName,
		ItemWeight:      in.ItemWeight,
		PickupCode:      pickupCode,
		CourierId:       in.CourierId,
		PickupStatus:    model.PickupStatusPending,
	}

	_, err := l.svcCtx.OrderModel.Create(l.ctx, o)
	if err != nil {
		l.Errorf("Create order error: %v", err)
		return nil, errors.New("创建订单失败")
	}

	return &pickup.CreatePickupResp{
		OrderNo:    orderNo,
		PickupCode: pickupCode,
	}, nil
}
