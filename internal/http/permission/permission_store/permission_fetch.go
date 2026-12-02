package permissionstore

import (
	"context"

	permissiondto "github.com/rajeshbond/smart/internal/http/permission/permission_dto"
)

func (s *PermissionStore) GetAllPermissions(ctx context.Context) ([]permissiondto.PermissionFullResponse, error) {
	query := `
        SELECT
            id,
            user_id,
            role_id,
            department_id,
            all_perm,
            create_perm,
            read_perm,
            update_perm,
            delete_perm,
            temp_update_permission
        FROM permission
        WHERE is_deleted = FALSE
        ORDER BY id DESC`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	// results := make([]permissiondto.PermissionFullResponse,0)

	// for rows.Next(){
	// 	var p permissiondto.PermissionFullResponse

	// 	err:= rows.Scan(
	// 		&p.ID,
	// 		&p.UserID,
	// 		&p.DepartmentID,
	// 		&p.AllPerm,

	// 	)
	// }

	return nil, nil

}
