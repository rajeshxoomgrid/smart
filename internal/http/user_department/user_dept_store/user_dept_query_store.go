package userdeptstore

// Create User Dept Tx

const queryCreateUserDepartment = `
	INSERT INTO user_department (
		tenant_id,
		user_id,
		department_id,
		created_by,
		updated_by
	)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING
		id,
		tenant_id,
		user_id,
		department_id,
		created_by,
		updated_by,
		is_deleted,
		created_at,
		updated_at,
		deleted_at
`
