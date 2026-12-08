package userdeptstore

import (
	"database/sql"
)

type UserDeptStore struct {
	db *sql.DB
}

func NewUserDeptStore(db *sql.DB) *UserDeptStore {
	return &UserDeptStore{
		db: db,
	}
}
