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

type ScanDeliveryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewScanDeliveryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ScanDeliveryLogic {
	return &ScanDeliveryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ScanDeliveryLogic) ScanDelivery(in *delivery.ScanDeliveryReq) (*delivery.ScanDeliveryResp, error) {
	if in.OrderNo == "" {
		return nil, errors.New("订单号不能为空")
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

	if o.PickupStatus != model.PickupStatusPicked {
		return nil, errors.New("订单尚未揽收，无法派送")
	}
	if o.DeliverStatus != model.DeliverStatusPending {
		return nil, errors.New("订单状态异常，无法开始派送")
	}
	if o.DeliverCourierId != in.CourierId {
		return nil, errors.New("该订单不属于当前快递员")
	}

	// 事务：更新派送状态 + 创建轨迹记录
	err = l.svcCtx.SqlConn.TransactCtx(l.ctx, func(ctx context.Context, session sqlx.Session) error {
		now := time.Now()
		res, err := session.ExecCtx(ctx,
			fmt.Sprintf("UPDATE `order` SET deliver_status = %d, updated_at = ? WHERE order_no = ? AND deliver_status = %d", model.DeliverStatusDelivering, model.DeliverStatusPending),
			now, in.OrderNo)
		if err != nil {
			return err
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return errors.New("订单状态异常，无法开始派送")
		}

		_, err = session.ExecCtx(ctx,
			"INSERT INTO `delivery_tracking` (order_no, status, description, operator, photo_url, created_at) VALUES (?, ?, ?, ?, ?, ?)",
			in.OrderNo, model.DeliverStatusDelivering, "快递员已取件，开始派送", fmt.Sprintf("courier:%d", in.CourierId), in.PhotoUrl, now)
		return err
	})
	if err != nil {
		l.Errorf("transaction error: %v", err)
		return nil, errors.New("更新派送状态失败")
	}

	return &delivery.ScanDeliveryResp{OrderNo: in.OrderNo}, nil
}
