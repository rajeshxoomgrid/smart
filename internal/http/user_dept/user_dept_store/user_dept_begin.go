package userdeptstore

import (
	"context"
	"database/sql"
)

func (s *UserDeptStore) BeginTx(
	ctx context.Context,
) (*sql.Tx, error) {
	return s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
}
