package model

import (
	"database/sql"
	"time"
)

type Cabinet struct {
	Id        int64     `db:"id"`
	Name      string    `db:"name"`
	Address   string    `db:"address"`
	Status    int       `db:"status"`
	CreatedAt time.Time `db:"created_at"`
}

type Box struct {
	Id        int64  `db:"id"`
	CabinetId int64  `db:"cabinet_id"`
	BoxNo     string `db:"box_no"`
	Size      int    `db:"size"`
	Status    int    `db:"status"`
}

type CabinetModel struct {
	db *sql.DB
}

func NewCabinetModel(db *sql.DB) *CabinetModel {
	return &CabinetModel{db: db}
}

func (m *CabinetModel) InsertCabinet(cabinet *Cabinet) (int64, error) {
	result, err := m.db.Exec(
		"INSERT INTO cabinets (name, address, status) VALUES (?, ?, ?)",
		cabinet.Name, cabinet.Address, cabinet.Status,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (m *CabinetModel) FindCabinetOne(id int64) (*Cabinet, error) {
	var cabinet Cabinet
	err := m.db.QueryRow("SELECT id, name, address, status, created_at FROM cabinets WHERE id = ?", id).
		Scan(&cabinet.Id, &cabinet.Name, &cabinet.Address, &cabinet.Status, &cabinet.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &cabinet, nil
}

func (m *CabinetModel) ListCabinets() ([]*Cabinet, error) {
	rows, err := m.db.Query("SELECT id, name, address, status, created_at FROM cabinets WHERE status = 1")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Cabinet
	for rows.Next() {
		var c Cabinet
		if err := rows.Scan(&c.Id, &c.Name, &c.Address, &c.Status, &c.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, &c)
	}
	return list, nil
}

func (m *CabinetModel) InsertBox(box *Box) (int64, error) {
	result, err := m.db.Exec(
		"INSERT INTO boxes (cabinet_id, box_no, size, status) VALUES (?, ?, ?, ?)",
		box.CabinetId, box.BoxNo, box.Size, box.Status,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (m *CabinetModel) ListFreeBoxes(cabinetId int64) ([]*Box, error) {
	rows, err := m.db.Query("SELECT id, cabinet_id, box_no, size, status FROM boxes WHERE cabinet_id = ? AND status = 0", cabinetId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*Box
	for rows.Next() {
		var b Box
		if err := rows.Scan(&b.Id, &b.CabinetId, &b.BoxNo, &b.Size, &b.Status); err != nil {
			return nil, err
		}
		list = append(list, &b)
	}
	return list, nil
}

func (m *CabinetModel) AllocateBox(boxId int64) (bool, error) {
	result, err := m.db.Exec("UPDATE boxes SET status = 1 WHERE id = ? AND status = 0", boxId)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}

func (m *CabinetModel) ReleaseBox(boxId int64) error {
	_, err := m.db.Exec("UPDATE boxes SET status = 0 WHERE id = ?", boxId)
	return err
}

func (m *CabinetModel) FindBoxOne(boxId int64) (*Box, error) {
	var box Box
	err := m.db.QueryRow("SELECT id, cabinet_id, box_no, size, status FROM boxes WHERE id = ?", boxId).
		Scan(&box.Id, &box.CabinetId, &box.BoxNo, &box.Size, &box.Status)
	if err != nil {
		return nil, err
	}
	return &box, nil
}

func (m *CabinetModel) GetCabinetStatus(cabinetId int64) (total int, free int, occupied int, err error) {
	err = m.db.QueryRow("SELECT COUNT(*) FROM boxes WHERE cabinet_id = ?", cabinetId).Scan(&total)
	if err != nil {
		return
	}
	err = m.db.QueryRow("SELECT COUNT(*) FROM boxes WHERE cabinet_id = ? AND status = 0", cabinetId).Scan(&free)
	if err != nil {
		return
	}
	err = m.db.QueryRow("SELECT COUNT(*) FROM boxes WHERE cabinet_id = ? AND status = 1", cabinetId).Scan(&occupied)
	return
}

func (m *CabinetModel) InsertBoxes(boxes []*Box) error {
	tx, err := m.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}()

	stmt, err := tx.Prepare("INSERT INTO boxes (cabinet_id, box_no, size, status) VALUES (?, ?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, b := range boxes {
		_, err = stmt.Exec(b.CabinetId, b.BoxNo, b.Size, b.Status)
		if err != nil {
			return err
		}
	}
	return nil
}
