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

type CompleteDeliveryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCompleteDeliveryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CompleteDeliveryLogic {
	return &CompleteDeliveryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CompleteDeliveryLogic) CompleteDelivery(in *delivery.CompleteDeliveryReq) (*delivery.CompleteDeliveryResp, error) {
	if in.OrderNo == "" {
		return nil, errors.New("订单号不能为空")
	}
	if in.RecipientName == "" {
		return nil, errors.New("签收人不能为空")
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
		return nil, errors.New("订单状态异常，无法妥投")
	}
	if o.DeliverCourierId != in.CourierId {
		return nil, errors.New("该订单不属于当前快递员")
	}

	// 事务：更新订单状态 + 创建轨迹记录
	err = l.svcCtx.SqlConn.TransactCtx(l.ctx, func(ctx context.Context, session sqlx.Session) error {
		now := time.Now()
		res, err := session.ExecCtx(ctx,
			fmt.Sprintf("UPDATE `order` SET deliver_status = %d, recipient_name = ?, deliver_photo = ?, delivered_at = ?, updated_at = ? WHERE order_no = ? AND deliver_status = %d", model.DeliverStatusDelivered, model.DeliverStatusDelivering),
			in.RecipientName, in.PhotoUrl, now, now, in.OrderNo)
		if err != nil {
			return err
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return errors.New("订单状态异常，无法妥投")
		}

		_, err = session.ExecCtx(ctx,
			"INSERT INTO `delivery_tracking` (order_no, status, description, operator, photo_url, created_at) VALUES (?, ?, ?, ?, ?, ?)",
			in.OrderNo, model.DeliverStatusDelivered, fmt.Sprintf("已妥投，签收人: %s", in.RecipientName), fmt.Sprintf("courier:%d", in.CourierId), in.PhotoUrl, now)
		return err
	})
	if err != nil {
		l.Errorf("transaction error: %v", err)
		return nil, errors.New("妥投失败")
	}

	return &delivery.CompleteDeliveryResp{OrderNo: in.OrderNo}, nil
}
