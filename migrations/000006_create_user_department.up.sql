
-- ============================================================
-- CREATE USER DEPARTMENT
-- UP MIGRATION
-- ============================================================


-- ============================================================
-- 1. SUPPORTING UNIQUE INDEX
-- Required for composite foreign key.
-- Existing department_master table.
-- ============================================================

CREATE UNIQUE INDEX IF NOT EXISTS
    uq_department_master_tenant_id_id
ON department_master (
    tenant_id,
    id
);


-- ============================================================
-- 2. CREATE USER DEPARTMENT TABLE
-- ============================================================

CREATE TABLE IF NOT EXISTS user_department (

    id BIGSERIAL PRIMARY KEY,

    tenant_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    department_id BIGINT NOT NULL,

    created_by BIGINT,
    updated_by BIGINT,
    deleted_by BIGINT,

    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    -- Department must belong to the same tenant
    CONSTRAINT fk_user_department_department
        FOREIGN KEY (tenant_id, department_id)
        REFERENCES department_master (tenant_id, id)
        ON DELETE CASCADE

);


-- ============================================================
-- 3. UNIQUE ACTIVE USER + DEPARTMENT PER TENANT
--
-- Same user can have multiple departments.
-- Duplicate department assignment is NOT allowed.
-- Deleted assignments can be recreated.
-- ============================================================

CREATE UNIQUE INDEX IF NOT EXISTS
    uq_user_department_active
ON user_department (
    tenant_id,
    user_id,
    department_id
)
WHERE is_deleted = FALSE;


-- ============================================================
-- 4. INDEXES
-- ============================================================

CREATE INDEX IF NOT EXISTS
    idx_user_department_tenant
ON user_department (tenant_id);


CREATE INDEX IF NOT EXISTS
    idx_user_department_user
ON user_department (tenant_id, user_id);


CREATE INDEX IF NOT EXISTS
    idx_user_department_department
ON user_department (tenant_id, department_id);


CREATE INDEX IF NOT EXISTS
    idx_user_department_is_deleted
ON user_department (is_deleted);


-- ============================================================
-- 5. UPDATED_AT TRIGGER
-- Requires update_updated_at_column() to exist.
-- ============================================================

DROP TRIGGER IF EXISTS
    trg_update_user_department_updated_at
ON user_department;

CREATE TRIGGER
    trg_update_user_department_updated_at
BEFORE UPDATE ON user_department
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();


-- ============================================================
-- END OF UP MIGRATION
-- ============================================================
