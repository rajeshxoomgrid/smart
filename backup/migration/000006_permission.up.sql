
-- =====================================================
-- CREATE PERMISSION TABLE
-- =====================================================

BEGIN;

-- =====================================================
-- 1. SUPPORTING UNIQUE INDEXES
-- Required for composite foreign keys
-- =====================================================

CREATE UNIQUE INDEX IF NOT EXISTS uq_user_tenant_id
ON public."user" (tenant_id, id);

CREATE UNIQUE INDEX IF NOT EXISTS uq_user_role_tenant_id
ON public.user_role (tenant_id, id);

CREATE UNIQUE INDEX IF NOT EXISTS uq_department_tenant_id
ON public.department_master (tenant_id, id);

-- =====================================================
-- 2. PERMISSION TABLE
-- =====================================================

CREATE TABLE public.permission (

    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    tenant_id BIGINT NOT NULL,

    user_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    department_id BIGINT NOT NULL,
    udid BIGINT NOT NULL,

    -- Permission flags
    create_perm BOOLEAN NOT NULL DEFAULT FALSE,
    read_perm BOOLEAN NOT NULL DEFAULT FALSE,
    update_perm BOOLEAN NOT NULL DEFAULT FALSE,
    delete_perm BOOLEAN NOT NULL DEFAULT FALSE,

    temp_update_permission BOOLEAN NOT NULL DEFAULT FALSE,
    super_permission BOOLEAN NOT NULL DEFAULT FALSE,

    -- Audit columns
    created_by BIGINT,
    updated_by BIGINT,
    deleted_by BIGINT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- Soft delete
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    deleted_at TIMESTAMPTZ,

    -- =================================================
    -- FOREIGN KEYS
    -- =================================================

    CONSTRAINT fk_permission_tenant
        FOREIGN KEY (tenant_id)
        REFERENCES public.tenant(id),

    CONSTRAINT fk_permission_user
        FOREIGN KEY (tenant_id, user_id)
        REFERENCES public."user"(tenant_id, id),

    CONSTRAINT fk_permission_role
        FOREIGN KEY (tenant_id, role_id)
        REFERENCES public.user_role(tenant_id, id),

    CONSTRAINT fk_permission_department
        FOREIGN KEY (tenant_id, department_id)
        REFERENCES public.department_master(tenant_id, id),

    -- Validate the user-department assignment
    CONSTRAINT fk_permission_user_department
        FOREIGN KEY (
            tenant_id,
            udid,
            user_id,
            department_id
        )
        REFERENCES public.user_department (
            tenant_id,
            id,
            user_id,
            department_id
        )
);

-- =====================================================
-- 3. UNIQUE ACTIVE PERMISSION
-- =====================================================

CREATE UNIQUE INDEX uq_permission_tenant_user_role_department
ON public.permission (
    tenant_id,
    user_id,
    role_id,
    department_id,
    udid
)
WHERE is_deleted = FALSE;

-- =====================================================
-- 4. LOOKUP INDEXES
-- =====================================================

CREATE INDEX idx_permission_tenant_user
ON public.permission (tenant_id, user_id);

CREATE INDEX idx_permission_tenant_role
ON public.permission (tenant_id, role_id);

CREATE INDEX idx_permission_tenant_department
ON public.permission (tenant_id, department_id);

CREATE INDEX idx_permission_tenant_udid
ON public.permission (tenant_id, udid);

-- =====================================================
-- 5. UPDATED_AT TRIGGER FUNCTION
-- =====================================================

CREATE OR REPLACE FUNCTION public.set_permission_updated_at()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$;

-- =====================================================
-- 6. UPDATED_AT TRIGGER
-- =====================================================

CREATE TRIGGER trg_permission_updated_at
BEFORE UPDATE ON public.permission
FOR EACH ROW
EXECUTE FUNCTION public.set_permission_updated_at();

COMMIT;
