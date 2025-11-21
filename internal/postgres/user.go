package postgres

import "database/sql"

type Users struct {
	db *sql.DB
}

func NewUsers(d *sql.DB) *Users {
	return &Users{db: d}
}
func (u *Users) Create() {
	return
}
