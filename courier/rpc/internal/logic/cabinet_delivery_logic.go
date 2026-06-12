package logic

import (
	"context"
	"errors"
	"fmt"
	"time"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/delivery"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type CabinetDeliveryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCabinetDeliveryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CabinetDeliveryLogic {
	return &CabinetDeliveryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CabinetDeliveryLogic) CabinetDelivery(in *delivery.CabinetDeliveryReq) (*delivery.CabinetDeliveryResp, error) {
	if in.OrderNo == "" {
		return nil, errors.New("订单号不能为空")
	}
	if in.CabinetId == "" {
		return nil, errors.New("快递柜ID不能为空")
	}
	if in.SlotId == "" {
		return nil, errors.New("柜格ID不能为空")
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

	if o.DeliverStatus != model.DeliverStatusDelivering {
		return nil, errors.New("订单状态异常，无法投柜")
	}
	if o.DeliverCourierId != in.CourierId {
		return nil, errors.New("该订单不属于当前快递员")
	}

	pickupCode := in.PickupCode
	if pickupCode == "" {
		pickupCode = model.GenPickupCode()
	}

	// 事务：更新订单状态 + 创建轨迹记录
	err = l.svcCtx.SqlConn.TransactCtx(l.ctx, func(ctx context.Context, session sqlx.Session) error {
		now := time.Now()
		res, err := session.ExecCtx(ctx,
			fmt.Sprintf("UPDATE `order` SET deliver_status = %d, cabinet_id = ?, cabinet_slot_id = ?, pickup_code = ?, updated_at = ? WHERE order_no = ? AND deliver_status = %d", model.DeliverStatusCabinet, model.DeliverStatusDelivering),
			in.CabinetId, in.SlotId, pickupCode, now, in.OrderNo)
		if err != nil {
			return err
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return errors.New("订单状态异常，无法投柜")
		}

		_, err = session.ExecCtx(ctx,
			"INSERT INTO `delivery_tracking` (order_no, status, description, operator, created_at) VALUES (?, ?, ?, ?, ?)",
			in.OrderNo, model.DeliverStatusCabinet, fmt.Sprintf("已投柜，柜号: %s，格口: %s", in.CabinetId, in.SlotId), fmt.Sprintf("courier:%d", in.CourierId), now)
		return err
	})
	if err != nil {
		l.Errorf("transaction error: %v", err)
		return nil, errors.New("投柜失败")
	}

	return &delivery.CabinetDeliveryResp{
		OrderNo:    in.OrderNo,
		PickupCode: pickupCode,
	}, nil
}
