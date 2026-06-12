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

type CourierLocation struct {
	Id        int64     `db:"id"`
	CourierId int64     `db:"courier_id"`
	Lng       string    `db:"lng"`
	Lat       string    `db:"lat"`
	Address   string    `db:"address"`
	CreatedAt time.Time `db:"created_at"`
}

type CourierLocationModel interface {
	Create(ctx context.Context, data *CourierLocation) (int64, error)
}

type defaultCourierLocationModel struct {
	sqlc.CachedConn
	table string
}

func NewCourierLocationModel(conn sqlx.SqlConn, c cache.CacheConf) CourierLocationModel {
	return &defaultCourierLocationModel{
		CachedConn: sqlc.NewConn(conn, c),
		table:      "`courier_location`",
	}
}

func (m *defaultCourierLocationModel) Create(ctx context.Context, data *CourierLocation) (int64, error) {
	result, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("INSERT INTO %s (courier_id, lng, lat, address, created_at) VALUES (?, ?, ?, ?, ?)", m.table)
		return conn.ExecCtx(ctx, query, data.CourierId, data.Lng, data.Lat, data.Address, time.Now())
	})
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
