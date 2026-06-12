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

var exceptionTypeText = map[int64]string{
	1: "拒收",
	2: "地址错误",
	3: "联系不上",
	4: "其他",
}

type AbnormalDeliveryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAbnormalDeliveryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AbnormalDeliveryLogic {
	return &AbnormalDeliveryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AbnormalDeliveryLogic) AbnormalDelivery(in *delivery.AbnormalDeliveryReq) (*delivery.AbnormalDeliveryResp, error) {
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

	if o.DeliverStatus != model.DeliverStatusPending && o.DeliverStatus != model.DeliverStatusDelivering {
		return nil, errors.New("当前状态不允许标记异常")
	}
	if o.DeliverCourierId != in.CourierId {
		return nil, errors.New("该订单不属于当前快递员")
	}

	desc := exceptionTypeText[in.ExceptionType]
	if in.Remark != "" {
		desc = fmt.Sprintf("异常：%s，备注：%s", desc, in.Remark)
	} else {
		desc = fmt.Sprintf("异常：%s", desc)
	}

	// 事务：更新订单状态 + 创建轨迹记录
	err = l.svcCtx.SqlConn.TransactCtx(l.ctx, func(ctx context.Context, session sqlx.Session) error {
		now := time.Now()
		res, err := session.ExecCtx(ctx,
			fmt.Sprintf("UPDATE `order` SET deliver_status = %d, deliver_exception_type = ?, deliver_exception_remark = ?, updated_at = ? WHERE order_no = ? AND deliver_status IN (%d, %d)", model.DeliverStatusException, model.DeliverStatusPending, model.DeliverStatusDelivering),
			in.ExceptionType, in.Remark, now, in.OrderNo)
		if err != nil {
			return err
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return errors.New("订单状态异常，无法标记异常")
		}

		_, err = session.ExecCtx(ctx,
			"INSERT INTO `delivery_tracking` (order_no, status, description, operator, created_at) VALUES (?, ?, ?, ?, ?)",
			in.OrderNo, model.DeliverStatusException, fmt.Sprintf("派送异常: %s", in.Remark), fmt.Sprintf("courier:%d", in.CourierId), now)
		return err
	})
	if err != nil {
		l.Errorf("transaction error: %v", err)
		return nil, errors.New("标记异常失败")
	}

	return &delivery.AbnormalDeliveryResp{OrderNo: in.OrderNo}, nil
}
