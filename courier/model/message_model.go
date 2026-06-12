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

type Message struct {
	Id        int64     `db:"id"`
	CourierId int64     `db:"courier_id"`
	MsgType   int64     `db:"msg_type"`
	Title     string    `db:"title"`
	Content   string    `db:"content"`
	OrderNo   string    `db:"order_no"`
	IsRead    int64     `db:"is_read"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

type MessageModel interface {
	Create(ctx context.Context, data *Message) (int64, error)
	FindListByCourierId(ctx context.Context, courierId, msgType, page, pageSize int64) ([]*Message, int64, error)
	CountUnread(ctx context.Context, courierId int64) (int64, error)
	UpdateRead(ctx context.Context, id, courierId int64) error
}

type defaultMessageModel struct {
	sqlc.CachedConn
	table string
}

func NewMessageModel(conn sqlx.SqlConn, c cache.CacheConf) MessageModel {
	return &defaultMessageModel{
		CachedConn: sqlc.NewConn(conn, c),
		table:      "`message`",
	}
}

func (m *defaultMessageModel) Create(ctx context.Context, data *Message) (int64, error) {
	result, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("INSERT INTO %s (courier_id, msg_type, title, content, order_no, is_read, created_at, updated_at) VALUES (?, ?, ?, ?, ?, 0, ?, ?)", m.table)
		return conn.ExecCtx(ctx, query, data.CourierId, data.MsgType, data.Title, data.Content, data.OrderNo, time.Now(), time.Now())
	})
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (m *defaultMessageModel) FindListByCourierId(ctx context.Context, courierId, msgType, page, pageSize int64) ([]*Message, int64, error) {
	var total int64
	var countQuery string
	if msgType > 0 {
		countQuery = fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE courier_id = ? AND msg_type = ?", m.table)
		if err := m.QueryRowNoCacheCtx(ctx, &total, countQuery, courierId, msgType); err != nil {
			return nil, 0, err
		}
	} else {
		countQuery = fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE courier_id = ?", m.table)
		if err := m.QueryRowNoCacheCtx(ctx, &total, countQuery, courierId); err != nil {
			return nil, 0, err
		}
	}

	if total == 0 {
		return []*Message{}, 0, nil
	}

	offset := (page - 1) * pageSize
	var messages []*Message
	var listQuery string
	if msgType > 0 {
		listQuery = fmt.Sprintf("SELECT * FROM %s WHERE courier_id = ? AND msg_type = ? ORDER BY created_at DESC LIMIT ? OFFSET ?", m.table)
		if err := m.QueryRowsNoCacheCtx(ctx, &messages, listQuery, courierId, msgType, pageSize, offset); err != nil {
			return nil, 0, err
		}
	} else {
		listQuery = fmt.Sprintf("SELECT * FROM %s WHERE courier_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?", m.table)
		if err := m.QueryRowsNoCacheCtx(ctx, &messages, listQuery, courierId, pageSize, offset); err != nil {
			return nil, 0, err
		}
	}

	return messages, total, nil
}

func (m *defaultMessageModel) CountUnread(ctx context.Context, courierId int64) (int64, error) {
	var count int64
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE courier_id = ? AND is_read = 0", m.table)
	err := m.QueryRowNoCacheCtx(ctx, &count, query, courierId)
	return count, err
}

func (m *defaultMessageModel) UpdateRead(ctx context.Context, id, courierId int64) error {
	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("UPDATE %s SET is_read = 1, updated_at = ? WHERE id = ? AND courier_id = ?", m.table)
		return conn.ExecCtx(ctx, query, time.Now(), id, courierId)
	})
	return err
}
