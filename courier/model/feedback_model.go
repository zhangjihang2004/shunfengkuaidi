package model

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ FeedbackModel = (*customFeedbackModel)(nil)

type (
	FeedbackModel interface {
		Create(ctx context.Context, data *Feedback) (int64, error)
		FindListByCourierId(ctx context.Context, courierId int64, page, pageSize int64) ([]*Feedback, error)
		CountByCourierId(ctx context.Context, courierId int64) (int64, error)
	}

	Feedback struct {
		Id        int64     `db:"id"`
		CourierId int64     `db:"courier_id"`
		Content   string    `db:"content"`
		Images    string    `db:"images"`
		Status    int64     `db:"status"`
		Reply     string    `db:"reply"`
		CreatedAt time.Time `db:"created_at"`
		UpdatedAt time.Time `db:"updated_at"`
	}

	customFeedbackModel struct {
		table    string
		conn     sqlx.SqlConn
		cacheConf cache.CacheConf
	}
)

func NewFeedbackModel(conn sqlx.SqlConn, c cache.CacheConf) FeedbackModel {
	return &customFeedbackModel{
		table:     "`feedback`",
		conn:      conn,
		cacheConf: c,
	}
}

func (m *customFeedbackModel) Create(ctx context.Context, data *Feedback) (int64, error) {
	query := fmt.Sprintf("INSERT INTO %s (courier_id, content, images, status) VALUES (?, ?, ?, ?)", m.table)
	result, err := m.conn.ExecCtx(ctx, query, data.CourierId, data.Content, data.Images, data.Status)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (m *customFeedbackModel) FindListByCourierId(ctx context.Context, courierId int64, page, pageSize int64) ([]*Feedback, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	// images / reply 列允许 NULL，go-sql 不能把 NULL 扫到 string，所以用 COALESCE 转空串
	query := fmt.Sprintf("SELECT id, courier_id, content, COALESCE(images, '') AS images, status, COALESCE(reply, '') AS reply, created_at, updated_at FROM %s WHERE courier_id = ? ORDER BY id DESC LIMIT ? OFFSET ?", m.table)
	var items []*Feedback
	if err := m.conn.QueryRowsCtx(ctx, &items, query, courierId, pageSize, offset); err != nil {
		return nil, err
	}
	return items, nil
}

func (m *customFeedbackModel) CountByCourierId(ctx context.Context, courierId int64) (int64, error) {
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE courier_id = ?", m.table)
	var count int64
	if err := m.conn.QueryRowCtx(ctx, &count, query, courierId); err != nil {
		return 0, err
	}
	return count, nil
}
