package userdeptstore

import (
	"context"
	"database/sql"
)

type UserDeptStore struct {
	db *sql.DB
}

func NewUserDeptStore(db *sql.DB) *UserDeptStore {
	return &UserDeptStore{db: db}
}

func (s *UserDeptStore) BeginTx(
	ctx context.Context,
) (*sql.Tx, error) {

	return s.db.BeginTx(
		ctx,
		&sql.TxOptions{
			Isolation: sql.LevelReadCommitted,
		},
	)
}
