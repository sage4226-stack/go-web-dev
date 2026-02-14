package user

import (
	"database/sql"
)

type Repository interface {
	Save(*User) error
	GetByID(int) (*User, error)
}

type sqlRepo struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqlRepo{db}
}

func (r *sqlRepo) Save(u *User) error {
	res, err := r.db.Exec("INSERT INTO users(name, password, gender) VALUES (?,?,?)", u.Name, u.Password, u.Gender)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	u.ID = int(id)
	return nil

}

func (r *sqlRepo) GetByID(id int) (*User, error) {
	u := &User{}
	err := r.db.QueryRow("SELECT id, name, gender FROM users WHERE id = ?", id).Scan(&u.ID, &u.Name, &u.Gender)
	if err != nil {
		return nil, err
	}
	return u, nil
}
