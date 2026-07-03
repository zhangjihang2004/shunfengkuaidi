package model

import (
	"database/sql"
	"time"
)

type User struct {
	Id        int64     `db:"id"`
	Phone     string    `db:"phone"`
	Password  string    `db:"password"`
	Nickname  string    `db:"nickname"`
	Role      int       `db:"role"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

type UserModel struct {
	db *sql.DB
}

func NewUserModel(db *sql.DB) *UserModel {
	return &UserModel{db: db}
}

func (m *UserModel) Insert(user *User) (int64, error) {
	result, err := m.db.Exec(
		"INSERT INTO users (phone, password, nickname, role) VALUES (?, ?, ?, ?)",
		user.Phone, user.Password, user.Nickname, user.Role,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (m *UserModel) FindOneByPhone(phone string) (*User, error) {
	var user User
	err := m.db.QueryRow("SELECT id, phone, password, nickname, role, created_at, updated_at FROM users WHERE phone = ?", phone).
		Scan(&user.Id, &user.Phone, &user.Password, &user.Nickname, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (m *UserModel) FindOne(id int64) (*User, error) {
	var user User
	err := m.db.QueryRow("SELECT id, phone, password, nickname, role, created_at, updated_at FROM users WHERE id = ?", id).
		Scan(&user.Id, &user.Phone, &user.Password, &user.Nickname, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
