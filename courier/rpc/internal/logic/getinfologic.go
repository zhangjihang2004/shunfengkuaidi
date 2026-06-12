package logic

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	"sfexpress/courier/model"
	"sfexpress/courier/rpc/internal/svc"
	"sfexpress/courier/rpc/pb/courier"
)

type GetInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetInfoLogic {
	return &GetInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetInfoLogic) GetInfo(in *courier.GetInfoReq) (*courier.GetInfoResp, error) {
	if in.CourierId <= 0 {
		return nil, errors.New("courierId 非法")
	}

	c, err := l.svcCtx.CourierModel.FindOne(l.ctx, in.CourierId)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, errors.New("快递员不存在")
		}
		l.Errorf("FindOne error: %v", err)
		return nil, errors.New("查询失败")
	}

	stat, err := l.countTodayTasks(in.CourierId)
	if err != nil {
		l.Errorf("countTodayTasks error: %v", err)
		stat = &courier.TodayTaskStat{}
	}

	return &courier.GetInfoResp{
		CourierInfo: &courier.CourierInfo{
			CourierId:    c.Id,
			Name:         c.Name,
			Phone:        c.Phone,
			Avatar:       c.Avatar,
			Outlet:       c.OutletName,
			OutletId:     c.OutletId,
			OnlineStatus: c.OnlineStatus,
			Role:         c.Role,
		},
		TodayStat: stat,
	}, nil
}

type todayTaskRow struct {
	PendingPickup   int64 `db:"pending_pickup"`
	PendingDelivery int64 `db:"pending_delivery"`
	FinishedPickup  int64 `db:"finished_pickup"`
	FinishedDeliver int64 `db:"finished_deliver"`
}

func (l *GetInfoLogic) countTodayTasks(courierId int64) (*courier.TodayTaskStat, error) {
	start := todayStart()
	end := start.Add(24 * time.Hour)

	var row todayTaskRow
	query := fmt.Sprintf(`SELECT
		SUM(CASE WHEN courier_id = ? AND pickup_status = %d AND created_at >= ? AND created_at < ? THEN 1 ELSE 0 END) AS pending_pickup,
		SUM(CASE WHEN deliver_courier_id = ? AND deliver_status = %d AND updated_at >= ? AND updated_at < ? THEN 1 ELSE 0 END) AS pending_delivery,
		SUM(CASE WHEN courier_id = ? AND pickup_status = %d AND updated_at >= ? AND updated_at < ? THEN 1 ELSE 0 END) AS finished_pickup,
		SUM(CASE WHEN deliver_courier_id = ? AND deliver_status = %d AND updated_at >= ? AND updated_at < ? THEN 1 ELSE 0 END) AS finished_deliver
	FROM `+"`order`"+` WHERE (courier_id = ? OR deliver_courier_id = ?) AND created_at >= ? AND created_at < ?`,
		model.PickupStatusPending, model.DeliverStatusPending, model.PickupStatusPicked, model.DeliverStatusDelivered)

	err := l.svcCtx.SqlConn.QueryRowCtx(l.ctx, &row, query,
		courierId, start, end,
		courierId, start, end,
		courierId, start, end,
		courierId, start, end,
		courierId, courierId, start, end)
	if err != nil {
		l.Errorf("QueryRowCtx error: %v", err)
		return nil, errors.New("查询今日任务统计失败")
	}

	return &courier.TodayTaskStat{
		PendingPickup:   row.PendingPickup,
		PendingDelivery: row.PendingDelivery,
		FinishedPickup:  row.FinishedPickup,
		FinishedDeliver: row.FinishedDeliver,
	}, nil
}

func todayStart() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}
