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

const (
	cacheCourierIdPrefix    = "cache:courier:id:"
	cacheCourierPhonePrefix = "cache:courier:phone:"
)

type Courier struct {
	Id           int64        `db:"id"`
	Name         string       `db:"name"`
	Phone        string       `db:"phone"`
	Password     string       `db:"password"`
	Avatar       string       `db:"avatar"`
	IdCard       string       `db:"id_card"`
	OutletId     int64        `db:"outlet_id"`
	OutletName   string       `db:"outlet_name"`
	Role         int64        `db:"role"`
	OnlineStatus int64        `db:"online_status"`
	Status       int64        `db:"status"`
	LastLoginAt  sql.NullTime `db:"last_login_at"`
	CreatedAt    time.Time    `db:"created_at"`
	UpdatedAt    time.Time    `db:"updated_at"`
}

type CourierModel interface {
	FindOne(ctx context.Context, id int64) (*Courier, error)
	FindOneByPhone(ctx context.Context, phone string) (*Courier, error)
	UpdateOnlineStatus(ctx context.Context, id, status int64) error
	UpdateLastLoginAt(ctx context.Context, id int64) error
}

type defaultCourierModel struct {
	sqlc.CachedConn
	table string
}

func NewCourierModel(conn sqlx.SqlConn, c cache.CacheConf) CourierModel {
	return &defaultCourierModel{
		CachedConn: sqlc.NewConn(conn, c),
		table:      "`courier`",
	}
}

func (m *defaultCourierModel) FindOne(ctx context.Context, id int64) (*Courier, error) {
	key := fmt.Sprintf("%s%d", cacheCourierIdPrefix, id)
	var c Courier
	err := m.QueryRowCtx(ctx, &c, key, func(ctx context.Context, conn sqlx.SqlConn, v any) error {
		query := fmt.Sprintf("SELECT * FROM %s WHERE id = ? LIMIT 1", m.table)
		return conn.QueryRowCtx(ctx, v, query, id)
	})
	switch err {
	case nil:
		return &c, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *defaultCourierModel) FindOneByPhone(ctx context.Context, phone string) (*Courier, error) {
	phoneKey := fmt.Sprintf("%s%s", cacheCourierPhonePrefix, phone)
	var c Courier
	err := m.QueryRowIndexCtx(ctx, &c, phoneKey,
		func(primary any) string {
			return fmt.Sprintf("%s%v", cacheCourierIdPrefix, primary)
		},
		func(ctx context.Context, conn sqlx.SqlConn, v any) (any, error) {
			query := fmt.Sprintf("SELECT * FROM %s WHERE phone = ? LIMIT 1", m.table)
			if err := conn.QueryRowCtx(ctx, &c, query, phone); err != nil {
				return nil, err
			}
			return c.Id, nil
		},
		func(ctx context.Context, conn sqlx.SqlConn, primary, v any) error {
			query := fmt.Sprintf("SELECT * FROM %s WHERE id = ? LIMIT 1", m.table)
			return conn.QueryRowCtx(ctx, v, query, primary)
		},
	)
	switch err {
	case nil:
		return &c, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *defaultCourierModel) UpdateOnlineStatus(ctx context.Context, id, status int64) error {
	idKey := fmt.Sprintf("%s%d", cacheCourierIdPrefix, id)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("UPDATE %s SET online_status = ?, updated_at = ? WHERE id = ?", m.table)
		return conn.ExecCtx(ctx, query, status, time.Now(), id)
	}, idKey)
	return err
}

func (m *defaultCourierModel) UpdateLastLoginAt(ctx context.Context, id int64) error {
	idKey := fmt.Sprintf("%s%d", cacheCourierIdPrefix, id)
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("UPDATE %s SET last_login_at = ? WHERE id = ?", m.table)
		return conn.ExecCtx(ctx, query, time.Now(), id)
	}, idKey)
	return err
}
