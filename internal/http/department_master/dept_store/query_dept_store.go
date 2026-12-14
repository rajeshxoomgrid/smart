package deptstore

// ============================================================
// COMMON SELECT COLUMNS
// ============================================================

const departmentSelectColumns = `
    id,
    tenant_id,
    department,
    created_by,
    updated_by,
    created_at,
    updated_at,
    is_deleted,
    deleted_at
`

// ============================================================
// CREATE
// ============================================================

const queryCreateDepartment = `
    INSERT INTO department_master (
        tenant_id,
        department,
        created_by,
        updated_by
       
    )
    VALUES (
        $1,
        $2,
        $3,
        $4
    )
    RETURNING
` + departmentSelectColumns

// New Create context

const queryNewCreateDepartment = `
    INSERT INTO department_master (
        tenant_id,
        department,
        created_by,
        updated_by
    )
    VALUES (
        $1,
        $2,
        $3,
        $4
    )
    RETURNING
` + departmentSelectColumns

// ============================================================
// GET BY ID
// ============================================================

const queryGetDepartmentByID = `
    SELECT
` + departmentSelectColumns + `
    FROM department_master
    WHERE
        id = $1
        AND is_deleted = FALSE
`

// ============================================================
// GET BY Department Name
// ============================================================
const queryGetDepartmentByName = `
    SELECT 
        ` + departmentSelectColumns + `
    FROM department_master
    WHERE
        department = $1
        AND is_deleted = FALSE
`

// ============================================================
// LIST
// ============================================================

const queryListDepartment = `
    SELECT
` + departmentSelectColumns + `
    FROM department_master
    WHERE
        is_deleted = FALSE
`

// ============================================================
// COUNT
// ============================================================

const queryCountDepartment = `
    SELECT COUNT(*)
    FROM department_master
    WHERE
        is_deleted = FALSE
`

// ============================================================
// UPDATE
// ============================================================

const queryUpdateDepartment = `
    UPDATE department_master
    SET
        department = $1,
        updated_by = $2,
        updated_at = CURRENT_TIMESTAMP
    WHERE
        id = $3
        AND is_deleted = FALSE
    RETURNING
` + departmentSelectColumns

// ============================================================
// SOFT DELETE
// ============================================================

const querySoftDeleteDepartment = `
    UPDATE department_master
    SET
        is_deleted = TRUE,
        deleted_at = CURRENT_TIMESTAMP,
        updated_by = $1,
        updated_at = CURRENT_TIMESTAMP
    WHERE
        id = $2
        tenant_id = $3
        AND is_deleted = FALSE
`

// ===========================================================
// List if all department tenant wise
// AND LOWER(department) <> 'systemadmin' as well not equal to
// ===========================================================
const queryListDepartments = `
    SELECT
        id,
        department,
        tenant_id,
        created_by,
        updated_by,
        created_at,
        updated_at,
        is_deleted,
        deleted_at
    FROM department_master
    WHERE tenant_id = $1
      AND is_deleted = false
      AND LOWER(department) != 'systemadmin'  
      AND LOWER(department) != 'all'  
      ORDER BY department ASC
`
