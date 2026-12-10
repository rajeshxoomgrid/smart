package userdeptservice

import (
	"context"
	"errors"
	"fmt"
)

// ============================================================
// DELETE
// ============================================================

func (s *UserDeptService) Delete(
	ctx context.Context,
	tenantID int64,
	actorID int64,
	id int64,
) error {

	if tenantID <= 0 || actorID <= 0 || id <= 0 {
		return errors.New("invalid tenant, actor or ID")
	}

	tx, err := s.UserDeptStore.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	err = s.UserDeptStore.Delete(
		ctx,
		tx,
		tenantID,
		actorID,
		id,
	)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}
