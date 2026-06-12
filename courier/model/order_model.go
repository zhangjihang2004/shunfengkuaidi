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
	cacheOrderIdPrefix         = "cache:order:id:"
	cacheOrderOrderNoPrefix    = "cache:order:no:"
	cacheOrderPickupCodePrefix = "cache:order:pickup_code:"
	cacheOrderTrackingNoPrefix = "cache:order:tracking_no:"
)

type Order struct {
	Id                      int64           `db:"id"`
	OrderNo                 string          `db:"order_no"`
	SenderName              string          `db:"sender_name"`
	SenderPhone             string          `db:"sender_phone"`
	SenderAddress           string          `db:"sender_address"`
	ReceiverName            string          `db:"receiver_name"`
	ReceiverPhone           string          `db:"receiver_phone"`
	ReceiverAddress         string          `db:"receiver_address"`
	ItemName                string          `db:"item_name"`
	ItemWeight              float64         `db:"item_weight"`
	ActualWeight            sql.NullFloat64 `db:"actual_weight"`
	PickupCode              string          `db:"pickup_code"`
	TrackingNo              string          `db:"tracking_no"`
	PhotoUrl                string          `db:"photo_url"`
	ExceptionType           int64           `db:"exception_type"`
	ExceptionRemark         string          `db:"exception_remark"`
	CourierId               int64           `db:"courier_id"`
	DeliverCourierId        int64           `db:"deliver_courier_id"`
	PickupStatus            int64           `db:"pickup_status"`
	DeliverStatus           int64           `db:"deliver_status"`
	DeliveredAt             sql.NullTime    `db:"delivered_at"`
	DeliverPhoto            string          `db:"deliver_photo"`
	RecipientName           string          `db:"recipient_name"`
	CabinetId               string          `db:"cabinet_id"`
	CabinetSlotId           string          `db:"cabinet_slot_id"`
	DeliverExceptionType    int64           `db:"deliver_exception_type"`
	DeliverExceptionRemark  string          `db:"deliver_exception_remark"`
	PickedAt                sql.NullTime    `db:"picked_at"`
	CreatedAt               time.Time       `db:"created_at"`
	UpdatedAt               time.Time       `db:"updated_at"`
}

type OrderModel interface {
	Create(ctx context.Context, data *Order) (int64, error)
	FindOneByOrderNo(ctx context.Context, orderNo string) (*Order, error)
	FindOneByPickupCode(ctx context.Context, pickupCode string) (*Order, error)
	FindOneByTrackingNo(ctx context.Context, trackingNo string) (*Order, error)
	UpdatePickup(ctx context.Context, orderNo, trackingNo string, actualWeight float64, photoUrl string) error
	UpdateAbnormal(ctx context.Context, orderNo string, exceptionType int64, remark string) error
	FindListByCourierId(ctx context.Context, courierId, pickupStatus, page, pageSize int64) ([]*Order, int64, error)
	FindListByDeliverCourierId(ctx context.Context, courierId, deliverStatus, page, pageSize int64) ([]*Order, int64, error)
	UpdateDeliverStatus(ctx context.Context, orderNo string, deliverStatus int64, courierId int64) error
	UpdateDelivered(ctx context.Context, orderNo string, recipientName, photoUrl string) error
	UpdateDeliverCabinet(ctx context.Context, orderNo, cabinetId, slotId, pickupCode string) error
	UpdateDeliverAbnormal(ctx context.Context, orderNo string, exceptionType int64, remark string) error
}

type defaultOrderModel struct {
	sqlc.CachedConn
	table string
}

func NewOrderModel(conn sqlx.SqlConn, c cache.CacheConf) OrderModel {
	return &defaultOrderModel{
		CachedConn: sqlc.NewConn(conn, c),
		table:      "`order`",
	}
}

func (m *defaultOrderModel) Create(ctx context.Context, data *Order) (int64, error) {
	orderNoKey := fmt.Sprintf("%s%s", cacheOrderOrderNoPrefix, data.OrderNo)
	pickupCodeKey := fmt.Sprintf("%s%s", cacheOrderPickupCodePrefix, data.PickupCode)
	result, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := `INSERT INTO ` + m.table + ` (order_no, sender_name, sender_phone, sender_address,
			receiver_name, receiver_phone, receiver_address, item_name, item_weight, pickup_code,
			courier_id, pickup_status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
		return conn.ExecCtx(ctx, query,
			data.OrderNo, data.SenderName, data.SenderPhone, data.SenderAddress,
			data.ReceiverName, data.ReceiverPhone, data.ReceiverAddress,
			data.ItemName, data.ItemWeight, data.PickupCode,
			data.CourierId, data.PickupStatus, time.Now(), time.Now())
	}, orderNoKey, pickupCodeKey)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (m *defaultOrderModel) FindOneByOrderNo(ctx context.Context, orderNo string) (*Order, error) {
	key := fmt.Sprintf("%s%s", cacheOrderOrderNoPrefix, orderNo)
	var o Order
	err := m.QueryRowIndexCtx(ctx, &o, key,
		func(primary any) string {
			return fmt.Sprintf("%s%v", cacheOrderIdPrefix, primary)
		},
		func(ctx context.Context, conn sqlx.SqlConn, v any) (any, error) {
			query := fmt.Sprintf("SELECT * FROM %s WHERE order_no = ? LIMIT 1", m.table)
			if err := conn.QueryRowCtx(ctx, &o, query, orderNo); err != nil {
				return nil, err
			}
			return o.Id, nil
		},
		func(ctx context.Context, conn sqlx.SqlConn, primary, v any) error {
			query := fmt.Sprintf("SELECT * FROM %s WHERE id = ? LIMIT 1", m.table)
			return conn.QueryRowCtx(ctx, v, query, primary)
		},
	)
	switch err {
	case nil:
		return &o, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *defaultOrderModel) FindOneByPickupCode(ctx context.Context, pickupCode string) (*Order, error) {
	key := fmt.Sprintf("%s%s", cacheOrderPickupCodePrefix, pickupCode)
	var o Order
	err := m.QueryRowIndexCtx(ctx, &o, key,
		func(primary any) string {
			return fmt.Sprintf("%s%v", cacheOrderIdPrefix, primary)
		},
		func(ctx context.Context, conn sqlx.SqlConn, v any) (any, error) {
			query := fmt.Sprintf("SELECT * FROM %s WHERE pickup_code = ? LIMIT 1", m.table)
			if err := conn.QueryRowCtx(ctx, &o, query, pickupCode); err != nil {
				return nil, err
			}
			return o.Id, nil
		},
		func(ctx context.Context, conn sqlx.SqlConn, primary, v any) error {
			query := fmt.Sprintf("SELECT * FROM %s WHERE id = ? LIMIT 1", m.table)
			return conn.QueryRowCtx(ctx, v, query, primary)
		},
	)
	switch err {
	case nil:
		return &o, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

func (m *defaultOrderModel) FindOneByTrackingNo(ctx context.Context, trackingNo string) (*Order, error) {
	key := fmt.Sprintf("%s%s", cacheOrderTrackingNoPrefix, trackingNo)
	var o Order
	err := m.QueryRowIndexCtx(ctx, &o, key,
		func(primary any) string {
			return fmt.Sprintf("%s%v", cacheOrderIdPrefix, primary)
		},
		func(ctx context.Context, conn sqlx.SqlConn, v any) (any, error) {
			query := fmt.Sprintf("SELECT * FROM %s WHERE tracking_no = ? LIMIT 1", m.table)
			if err := conn.QueryRowCtx(ctx, &o, query, trackingNo); err != nil {
				return nil, err
			}
			return o.Id, nil
		},
		func(ctx context.Context, conn sqlx.SqlConn, primary, v any) error {
			query := fmt.Sprintf("SELECT * FROM %s WHERE id = ? LIMIT 1", m.table)
			return conn.QueryRowCtx(ctx, v, query, primary)
		},
	)
	switch err {
	case nil:
		return &o, nil
	case sqlc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

// orderCacheKeys 返回订单相关的所有缓存 key
func (m *defaultOrderModel) orderCacheKeys(orderNo string, id int64, extraKeys ...string) []string {
	keys := []string{fmt.Sprintf("%s%s", cacheOrderOrderNoPrefix, orderNo)}
	if id > 0 {
		keys = append(keys, fmt.Sprintf("%s%d", cacheOrderIdPrefix, id))
	}
	keys = append(keys, extraKeys...)
	return keys
}

func (m *defaultOrderModel) UpdatePickup(ctx context.Context, orderNo, trackingNo string, actualWeight float64, photoUrl string) error {
	o, err := m.FindOneByOrderNo(ctx, orderNo)
	if err != nil {
		return err
	}
	extra := []string{fmt.Sprintf("%s%s", cacheOrderTrackingNoPrefix, trackingNo)}
	if o.TrackingNo != "" && o.TrackingNo != trackingNo {
		extra = append(extra, fmt.Sprintf("%s%s", cacheOrderTrackingNoPrefix, o.TrackingNo))
	}
	_, err = m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := `UPDATE ` + m.table + ` SET pickup_status = 2, tracking_no = ?, actual_weight = ?,
			photo_url = ?, picked_at = ?, updated_at = ? WHERE order_no = ? AND pickup_status = 1`
		return conn.ExecCtx(ctx, query, trackingNo, actualWeight, photoUrl, time.Now(), time.Now(), orderNo)
	}, m.orderCacheKeys(orderNo, o.Id, extra...)...)
	return err
}

func (m *defaultOrderModel) UpdateAbnormal(ctx context.Context, orderNo string, exceptionType int64, remark string) error {
	o, err := m.FindOneByOrderNo(ctx, orderNo)
	if err != nil {
		return err
	}
	_, err = m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := `UPDATE ` + m.table + ` SET pickup_status = 3, exception_type = ?, exception_remark = ?,
			updated_at = ? WHERE order_no = ? AND pickup_status = 1`
		return conn.ExecCtx(ctx, query, exceptionType, remark, time.Now(), orderNo)
	}, m.orderCacheKeys(orderNo, o.Id)...)
	return err
}

func (m *defaultOrderModel) FindListByCourierId(ctx context.Context, courierId, pickupStatus, page, pageSize int64) ([]*Order, int64, error) {
	var total int64
	if pickupStatus > 0 {
		if err := m.QueryRowNoCacheCtx(ctx, &total,
			fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE courier_id = ? AND pickup_status = ?", m.table),
			courierId, pickupStatus); err != nil {
			return nil, 0, err
		}
	} else {
		if err := m.QueryRowNoCacheCtx(ctx, &total,
			fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE courier_id = ?", m.table),
			courierId); err != nil {
			return nil, 0, err
		}
	}

	if total == 0 {
		return []*Order{}, 0, nil
	}

	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * pageSize
	var orders []*Order
	if pickupStatus > 0 {
		if err := m.QueryRowsNoCacheCtx(ctx, &orders,
			fmt.Sprintf("SELECT * FROM %s WHERE courier_id = ? AND pickup_status = ? ORDER BY created_at DESC LIMIT ? OFFSET ?", m.table),
			courierId, pickupStatus, pageSize, offset); err != nil {
			return nil, 0, err
		}
	} else {
		if err := m.QueryRowsNoCacheCtx(ctx, &orders,
			fmt.Sprintf("SELECT * FROM %s WHERE courier_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?", m.table),
			courierId, pageSize, offset); err != nil {
			return nil, 0, err
		}
	}

	return orders, total, nil
}

func (m *defaultOrderModel) FindListByDeliverCourierId(ctx context.Context, courierId, deliverStatus, page, pageSize int64) ([]*Order, int64, error) {
	var total int64
	if deliverStatus > 0 {
		if err := m.QueryRowNoCacheCtx(ctx, &total,
			fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE deliver_courier_id = ? AND deliver_status = ?", m.table),
			courierId, deliverStatus); err != nil {
			return nil, 0, err
		}
	} else {
		if err := m.QueryRowNoCacheCtx(ctx, &total,
			fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE deliver_courier_id = ?", m.table),
			courierId); err != nil {
			return nil, 0, err
		}
	}

	if total == 0 {
		return []*Order{}, 0, nil
	}

	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * pageSize
	var orders []*Order
	if deliverStatus > 0 {
		if err := m.QueryRowsNoCacheCtx(ctx, &orders,
			fmt.Sprintf("SELECT * FROM %s WHERE deliver_courier_id = ? AND deliver_status = ? ORDER BY created_at DESC LIMIT ? OFFSET ?", m.table),
			courierId, deliverStatus, pageSize, offset); err != nil {
			return nil, 0, err
		}
	} else {
		if err := m.QueryRowsNoCacheCtx(ctx, &orders,
			fmt.Sprintf("SELECT * FROM %s WHERE deliver_courier_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?", m.table),
			courierId, pageSize, offset); err != nil {
			return nil, 0, err
		}
	}

	return orders, total, nil
}

func (m *defaultOrderModel) UpdateDeliverStatus(ctx context.Context, orderNo string, deliverStatus int64, courierId int64) error {
	o, err := m.FindOneByOrderNo(ctx, orderNo)
	if err != nil {
		return err
	}
	_, err = m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("UPDATE %s SET deliver_status = ?, deliver_courier_id = ?, updated_at = ? WHERE order_no = ?", m.table)
		return conn.ExecCtx(ctx, query, deliverStatus, courierId, time.Now(), orderNo)
	}, m.orderCacheKeys(orderNo, o.Id)...)
	return err
}

func (m *defaultOrderModel) UpdateDelivered(ctx context.Context, orderNo string, recipientName, photoUrl string) error {
	o, err := m.FindOneByOrderNo(ctx, orderNo)
	if err != nil {
		return err
	}
	_, err = m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("UPDATE %s SET deliver_status = 3, recipient_name = ?, deliver_photo = ?, delivered_at = ?, updated_at = ? WHERE order_no = ?", m.table)
		return conn.ExecCtx(ctx, query, recipientName, photoUrl, time.Now(), time.Now(), orderNo)
	}, m.orderCacheKeys(orderNo, o.Id)...)
	return err
}

func (m *defaultOrderModel) UpdateDeliverCabinet(ctx context.Context, orderNo, cabinetId, slotId, pickupCode string) error {
	o, err := m.FindOneByOrderNo(ctx, orderNo)
	if err != nil {
		return err
	}
	extra := []string{fmt.Sprintf("%s%s", cacheOrderPickupCodePrefix, pickupCode)}
	if o.PickupCode != "" && o.PickupCode != pickupCode {
		extra = append(extra, fmt.Sprintf("%s%s", cacheOrderPickupCodePrefix, o.PickupCode))
	}
	_, err = m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("UPDATE %s SET deliver_status = 4, cabinet_id = ?, cabinet_slot_id = ?, pickup_code = ?, updated_at = ? WHERE order_no = ?", m.table)
		return conn.ExecCtx(ctx, query, cabinetId, slotId, pickupCode, time.Now(), orderNo)
	}, m.orderCacheKeys(orderNo, o.Id, extra...)...)
	return err
}

func (m *defaultOrderModel) UpdateDeliverAbnormal(ctx context.Context, orderNo string, exceptionType int64, remark string) error {
	o, err := m.FindOneByOrderNo(ctx, orderNo)
	if err != nil {
		return err
	}
	_, err = m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (sql.Result, error) {
		query := fmt.Sprintf("UPDATE %s SET deliver_status = 5, deliver_exception_type = ?, deliver_exception_remark = ?, updated_at = ? WHERE order_no = ?", m.table)
		return conn.ExecCtx(ctx, query, exceptionType, remark, time.Now(), orderNo)
	}, m.orderCacheKeys(orderNo, o.Id)...)
	return err
}
