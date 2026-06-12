package logic

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/stat"
)

type TodayStatLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewTodayStatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TodayStatLogic {
	return &TodayStatLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *TodayStatLogic) TodayStat(in *stat.TodayStatReq) (*stat.TodayStatResp, error) {
	if in.CourierId <= 0 {
		return nil, errors.New("courierId 非法")
	}

	start := todayStart()
	end := start.Add(24 * time.Hour)

	var row struct {
		PendingPickup   int64 `db:"pending_pickup"`
		PendingDelivery int64 `db:"pending_delivery"`
		FinishedPickup  int64 `db:"finished_pickup"`
		FinishedDeliver int64 `db:"finished_deliver"`
	}

	query := fmt.Sprintf(`SELECT
		SUM(CASE WHEN courier_id = ? AND pickup_status = %d AND created_at >= ? AND created_at < ? THEN 1 ELSE 0 END) AS pending_pickup,
		SUM(CASE WHEN deliver_courier_id = ? AND deliver_status = %d AND updated_at >= ? AND updated_at < ? THEN 1 ELSE 0 END) AS pending_delivery,
		SUM(CASE WHEN courier_id = ? AND pickup_status = %d AND updated_at >= ? AND updated_at < ? THEN 1 ELSE 0 END) AS finished_pickup,
		SUM(CASE WHEN deliver_courier_id = ? AND deliver_status IN (%d,%d,%d) AND updated_at >= ? AND updated_at < ? THEN 1 ELSE 0 END) AS finished_deliver
	FROM `+"`order`"+` WHERE (courier_id = ? OR deliver_courier_id = ?) AND created_at >= ? AND created_at < ?`,
		model.PickupStatusPending, model.DeliverStatusPending, model.PickupStatusPicked,
		model.DeliverStatusDelivering, model.DeliverStatusDelivered, model.DeliverStatusCabinet)

	err := l.svcCtx.SqlConn.QueryRowCtx(l.ctx, &row, query,
		in.CourierId, start, end,
		in.CourierId, start, end,
		in.CourierId, start, end,
		in.CourierId, start, end,
		in.CourierId, in.CourierId, start, end)
	if err != nil {
		l.Errorf("countTodayTasks error: %v", err)
		return nil, errors.New("查询统计失败")
	}

	var deliveryRate float64
	totalDeliver := row.FinishedDeliver + row.PendingDelivery
	if totalDeliver > 0 {
		deliveryRate = float64(row.FinishedDeliver) / float64(totalDeliver) * 100
	}

	return &stat.TodayStatResp{
		PendingPickup:   row.PendingPickup,
		PendingDelivery: row.PendingDelivery,
		FinishedPickup:  row.FinishedPickup,
		FinishedDeliver: row.FinishedDeliver,
		DeliveryRate:    deliveryRate,
	}, nil
}
