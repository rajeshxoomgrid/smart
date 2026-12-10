
-- ============================================================
-- CREATE USER DEPARTMENT WITH PERMISSIONS
-- UP MIGRATION
-- ============================================================

BEGIN;

-- ============================================================
-- 1. SUPPORTING UNIQUE INDEX
-- Required for composite foreign key.
-- ============================================================

CREATE UNIQUE INDEX IF NOT EXISTS
    uq_department_master_tenant_id_id
ON public.department_master (
    tenant_id,
    id
);


-- ============================================================
-- 2. CREATE USER DEPARTMENT TABLE
-- ============================================================

CREATE TABLE IF NOT EXISTS public.user_department (

    id BIGSERIAL PRIMARY KEY,

    tenant_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    department_id BIGINT NOT NULL,

    -- ========================================================
    -- PERMISSION FLAGS
    -- ========================================================

    create_perm BOOLEAN NOT NULL DEFAULT FALSE,
    read_perm BOOLEAN NOT NULL DEFAULT FALSE,
    update_perm BOOLEAN NOT NULL DEFAULT FALSE,
    delete_perm BOOLEAN NOT NULL DEFAULT FALSE,
    view BOOLEAN NOT NULL DEFAULT FALSE,

    temp_update_permission BOOLEAN NOT NULL DEFAULT FALSE,
    super_permission BOOLEAN NOT NULL DEFAULT FALSE,

    -- ========================================================
    -- AUDIT COLUMNS
    -- ========================================================

    created_by BIGINT,
    updated_by BIGINT,
    deleted_by BIGINT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- ========================================================
    -- SOFT DELETE
    -- ========================================================

    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    deleted_at TIMESTAMPTZ,

    -- ========================================================
    -- FOREIGN KEY
    -- Department must belong to the same tenant.
    -- ========================================================

    CONSTRAINT fk_user_department_department
        FOREIGN KEY (tenant_id, department_id)
        REFERENCES public.department_master (tenant_id, id)
        ON DELETE CASCADE

);


-- ============================================================
-- 3. REQUIRED UNIQUE INDEX
--
-- Retained for any other tables that need to reference
-- this user-department assignment using a composite FK.
-- ============================================================

CREATE UNIQUE INDEX IF NOT EXISTS
    uq_user_department_tenant_id_user_department
ON public.user_department (
    tenant_id,
    id,
    user_id,
    department_id
);


-- ============================================================
-- 4. UNIQUE ACTIVE USER + DEPARTMENT
--
-- Same user can have multiple departments.
-- Duplicate active assignment is NOT allowed.
-- Deleted assignments can be recreated.
-- ============================================================

CREATE UNIQUE INDEX IF NOT EXISTS
    uq_user_department_active
ON public.user_department (
    tenant_id,
    user_id,
    department_id
)
WHERE is_deleted = FALSE;


-- ============================================================
-- 5. LOOKUP INDEXES
-- ============================================================

CREATE INDEX IF NOT EXISTS
    idx_user_department_tenant
ON public.user_department (tenant_id);

CREATE INDEX IF NOT EXISTS
    idx_user_department_user
ON public.user_department (tenant_id, user_id);

CREATE INDEX IF NOT EXISTS
    idx_user_department_department
ON public.user_department (tenant_id, department_id);

CREATE INDEX IF NOT EXISTS
    idx_user_department_is_deleted
ON public.user_department (is_deleted);


-- ============================================================
-- 6. UPDATED_AT TRIGGER
-- Requires public.update_updated_at_column() to exist.
-- ============================================================

DROP TRIGGER IF EXISTS
    trg_update_user_department_updated_at
ON public.user_department;

CREATE TRIGGER
    trg_update_user_department_updated_at
BEFORE UPDATE ON public.user_department
FOR EACH ROW
EXECUTE FUNCTION public.update_updated_at_column();


COMMIT;

-- ============================================================
-- END OF UP MIGRATION
-- ============================================================
