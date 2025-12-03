package postgres

import (
	"database/sql"
	"github.com/aleks55281/finance-tracker.git/internal/domain"
)

type Users struct {
	db *sql.DB
}

func NewUsers(d *sql.DB) *Users {
	return &Users{db: d}
}
func (u *Users) Create(user domain.User) error {
	_, err := u.db.Exec("INSERT INTO users(name, email, password) values ($1, $2, $3)", user.Login, user.Email, user.Pass)
	if err != nil {
		return err
	}
	return nil
}

//func (u *Users) FindUser(name string) domain.User {
//	var user domain.User
//	row := u.db.QueryRow("SELECT * FROM USERS WHERE NAME=$1", name)
//	row.Scan(&user.Login, &user.Email, &user.Pass)
//
//	}
//}
