package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type DeliveryTracking struct {
	Id          int64          `db:"id"`
	OrderNo     string         `db:"order_no"`
	Status      int64          `db:"status"`
	Description string         `db:"description"`
	Operator    string         `db:"operator"`
	Lng         string         `db:"lng"`
	Lat         string         `db:"lat"`
	PhotoUrl    string         `db:"photo_url"`
	Extra       sql.NullString `db:"extra"`
	CreatedAt   time.Time      `db:"created_at"`
}

type DeliveryTrackingModel interface {
	Create(ctx context.Context, data *DeliveryTracking) (int64, error)
	FindByOrderNo(ctx context.Context, orderNo string) ([]*DeliveryTracking, error)
}

type defaultDeliveryTrackingModel struct {
	sqlc.CachedConn
	table string
}

func NewDeliveryTrackingModel(conn sqlx.SqlConn, c cache.CacheConf) DeliveryTrackingModel {
	return &defaultDeliveryTrackingModel{
		CachedConn: sqlc.NewConn(conn, c),
		table:      "`delivery_tracking`",
	}
}

func (m *defaultDeliveryTrackingModel) Create(ctx context.Context, data *DeliveryTracking) (int64, error) {
	result, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("INSERT INTO %s (order_no, status, description, operator, lng, lat, photo_url, extra, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)", m.table)
		return conn.ExecCtx(ctx, query,
			data.OrderNo, data.Status, data.Description, data.Operator,
			data.Lng, data.Lat, data.PhotoUrl, data.Extra, time.Now())
	})
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (m *defaultDeliveryTrackingModel) FindByOrderNo(ctx context.Context, orderNo string) ([]*DeliveryTracking, error) {
	var items []*DeliveryTracking
	err := m.QueryRowsNoCacheCtx(ctx, &items,
		fmt.Sprintf("SELECT * FROM %s WHERE order_no = ? ORDER BY created_at ASC", m.table),
		orderNo)
	return items, err
}
