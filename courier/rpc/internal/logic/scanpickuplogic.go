package logic

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/pickup"
)

type ScanPickupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewScanPickupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ScanPickupLogic {
	return &ScanPickupLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ScanPickupLogic) ScanPickup(in *pickup.ScanPickupReq) (*pickup.ScanPickupResp, error) {
	if in.OrderNo == "" && in.PickupCode == "" {
		return nil, errors.New("订单号或取件码至少传一个")
	}
	if in.CourierId <= 0 {
		return nil, errors.New("快递员ID非法")
	}
	if in.ActualWeight <= 0 {
		return nil, errors.New("实际重量必须大于0")
	}

	// 通过订单号或取件码查找订单
	var o *model.Order
	var err error
	if in.OrderNo != "" {
		o, err = l.svcCtx.OrderModel.FindOneByOrderNo(l.ctx, in.OrderNo)
	} else {
		o, err = l.svcCtx.OrderModel.FindOneByPickupCode(l.ctx, in.PickupCode)
	}
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, errors.New("订单不存在")
		}
		l.Errorf("FindOneByOrderNo error: %v", err)
		return nil, errors.New("查询订单失败")
	}

	// 校验订单属于当前小哥
	if o.CourierId != in.CourierId {
		return nil, errors.New("该订单不属于当前快递员")
	}
	if o.PickupStatus != model.PickupStatusPending {
		return nil, errors.New("订单状态异常，无法揽收")
	}

	// 生成运单号
	trackingNo := model.GenTrackingNo()

	// 事务：更新揽收状态 + 设置派送状态
	err = l.svcCtx.SqlConn.TransactCtx(l.ctx, func(ctx context.Context, session sqlx.Session) error {
		now := time.Now()
		// 更新订单状态：待取 → 已揽收（乐观锁：AND pickup_status = 待取）
		res, err := session.ExecCtx(ctx,
			fmt.Sprintf("UPDATE `order` SET pickup_status = %d, tracking_no = ?, actual_weight = ?, photo_url = ?, picked_at = ?, updated_at = ? WHERE order_no = ? AND pickup_status = %d", model.PickupStatusPicked, model.PickupStatusPending),
			trackingNo, in.ActualWeight, in.PhotoUrl, now, now, o.OrderNo)
		if err != nil {
			return err
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return errors.New("订单已被揽收或状态异常")
		}

		// 设置派件状态为待派送，分配派件快递员
		res2, err := session.ExecCtx(ctx,
			fmt.Sprintf("UPDATE `order` SET deliver_status = %d, deliver_courier_id = ?, updated_at = ? WHERE order_no = ? AND deliver_status = 0", model.DeliverStatusPending),
			in.CourierId, now, o.OrderNo)
		if err != nil {
			return err
		}
		affected2, _ := res2.RowsAffected()
		if affected2 == 0 {
			return errors.New("订单派送状态异常")
		}
		return nil
	})
	if err != nil {
		l.Errorf("transaction error: %v", err)
		return nil, errors.New("揽收失败")
	}

	return &pickup.ScanPickupResp{
		TrackingNo: trackingNo,
		OrderNo:    o.OrderNo,
	}, nil
}
