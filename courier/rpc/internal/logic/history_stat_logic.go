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

type HistoryStatLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewHistoryStatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HistoryStatLogic {
	return &HistoryStatLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

type historyRow struct {
	Date         string `db:"dt"`
	PickupCount  int64  `db:"pickup_count"`
	DeliverCount int64  `db:"deliver_count"`
}

func (l *HistoryStatLogic) HistoryStat(in *stat.HistoryStatReq) (*stat.HistoryStatResp, error) {
	if in.CourierId <= 0 {
		return nil, errors.New("courierId 非法")
	}
	days := in.Days
	if days <= 0 || days > 365 {
		days = 30
	}

	since := time.Now().AddDate(0, 0, -int(days))

	var rows []historyRow
	err := l.svcCtx.SqlConn.QueryRowsPartialCtx(l.ctx, &rows,
		fmt.Sprintf(`SELECT DATE(created_at) AS dt,
			SUM(CASE WHEN courier_id = ? THEN 1 ELSE 0 END) AS pickup_count,
			SUM(CASE WHEN deliver_courier_id = ? AND deliver_status IN (%d,%d,%d) THEN 1 ELSE 0 END) AS deliver_count
		FROM `+"`order`"+`
		WHERE (courier_id = ? OR deliver_courier_id = ?)
			AND created_at >= ?
		GROUP BY DATE(created_at)
		ORDER BY dt`,
			model.DeliverStatusDelivering, model.DeliverStatusDelivered, model.DeliverStatusCabinet),
		in.CourierId, in.CourierId, in.CourierId, in.CourierId, since)
	if err != nil {
		l.Errorf("HistoryStat query error: %v", err)
		return nil, errors.New("查询历史统计失败")
	}

	items := make([]*stat.HistoryDayItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, &stat.HistoryDayItem{
			Date:         r.Date,
			PickupCount:  r.PickupCount,
			DeliverCount: r.DeliverCount,
		})
	}

	return &stat.HistoryStatResp{Days: items}, nil
}
