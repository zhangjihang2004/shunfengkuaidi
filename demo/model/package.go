package model

import (
	"database/sql"
	"time"
)

type Package struct {
	Id         int64      `db:"id"`
	TrackingNo string     `db:"tracking_no"`
	CourierId  int64      `db:"courier_id"`
	UserPhone  string     `db:"user_phone"`
	CabinetId  int64      `db:"cabinet_id"`
	BoxId      int64      `db:"box_id"`
	PickupCode string     `db:"pickup_code"`
	Status     int        `db:"status"`
	StoredAt   time.Time  `db:"stored_at"`
	PickedAt   *time.Time `db:"picked_at"`
}

type PackageModel struct {
	db *sql.DB
}

func NewPackageModel(db *sql.DB) *PackageModel {
	return &PackageModel{db: db}
}

func (m *PackageModel) Insert(pkg *Package) (int64, error) {
	result, err := m.db.Exec(
		"INSERT INTO packages (tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status) VALUES (?, ?, ?, ?, ?, ?, ?)",
		pkg.TrackingNo, pkg.CourierId, pkg.UserPhone, pkg.CabinetId, pkg.BoxId, pkg.PickupCode, pkg.Status,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (m *PackageModel) FindOneByPickupCode(code string) (*Package, error) {
	var pkg Package
	var pickedAt sql.NullTime
	err := m.db.QueryRow("SELECT id, tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status, stored_at, picked_at FROM packages WHERE pickup_code = ?", code).
		Scan(&pkg.Id, &pkg.TrackingNo, &pkg.CourierId, &pkg.UserPhone, &pkg.CabinetId, &pkg.BoxId, &pkg.PickupCode, &pkg.Status, &pkg.StoredAt, &pickedAt)
	if err != nil {
		return nil, err
	}
	if pickedAt.Valid {
		pkg.PickedAt = &pickedAt.Time
	}
	return &pkg, nil
}

func (m *PackageModel) FindOneByTrackingNo(trackingNo string) (*Package, error) {
	var pkg Package
	var pickedAt sql.NullTime
	err := m.db.QueryRow("SELECT id, tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status, stored_at, picked_at FROM packages WHERE tracking_no = ?", trackingNo).
		Scan(&pkg.Id, &pkg.TrackingNo, &pkg.CourierId, &pkg.UserPhone, &pkg.CabinetId, &pkg.BoxId, &pkg.PickupCode, &pkg.Status, &pkg.StoredAt, &pickedAt)
	if err != nil {
		return nil, err
	}
	if pickedAt.Valid {
		pkg.PickedAt = &pickedAt.Time
	}
	return &pkg, nil
}

func (m *PackageModel) UpdateStatusToPicked(id int64) error {
	_, err := m.db.Exec("UPDATE packages SET status = 1, picked_at = NOW() WHERE id = ?", id)
	return err
}

func (m *PackageModel) ListByUserPhone(phone string) ([]*Package, error) {
	rows, err := m.db.Query("SELECT id, tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status, stored_at, picked_at FROM packages WHERE user_phone = ? ORDER BY stored_at DESC", phone)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Package
	for rows.Next() {
		var pkg Package
		var pickedAt sql.NullTime
		if err := rows.Scan(&pkg.Id, &pkg.TrackingNo, &pkg.CourierId, &pkg.UserPhone, &pkg.CabinetId, &pkg.BoxId, &pkg.PickupCode, &pkg.Status, &pkg.StoredAt, &pickedAt); err != nil {
			return nil, err
		}
		if pickedAt.Valid {
			pkg.PickedAt = &pickedAt.Time
		}
		list = append(list, &pkg)
	}
	return list, nil
}

func (m *PackageModel) ListByCourierId(courierId int64) ([]*Package, error) {
	rows, err := m.db.Query("SELECT id, tracking_no, courier_id, user_phone, cabinet_id, box_id, pickup_code, status, stored_at, picked_at FROM packages WHERE courier_id = ? ORDER BY stored_at DESC", courierId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Package
	for rows.Next() {
		var pkg Package
		var pickedAt sql.NullTime
		if err := rows.Scan(&pkg.Id, &pkg.TrackingNo, &pkg.CourierId, &pkg.UserPhone, &pkg.CabinetId, &pkg.BoxId, &pkg.PickupCode, &pkg.Status, &pkg.StoredAt, &pickedAt); err != nil {
			return nil, err
		}
		if pickedAt.Valid {
			pkg.PickedAt = &pickedAt.Time
		}
		list = append(list, &pkg)
	}
	return list, nil
}
