
-- ============================================================
-- DROP USER DEPARTMENT
-- DOWN MIGRATION
-- ============================================================

BEGIN;

-- ============================================================
-- 1. DROP TRIGGER
-- ============================================================

DROP TRIGGER IF EXISTS
    trg_update_user_department_updated_at
ON public.user_department;


-- ============================================================
-- 2. DROP TABLE
-- ============================================================

DROP TABLE IF EXISTS public.user_department CASCADE;


-- ============================================================
-- 3. DROP SUPPORTING INDEX
-- Only if it is exclusively owned by this migration.
-- ============================================================

DROP INDEX IF EXISTS
    public.uq_department_master_tenant_id_id;


COMMIT;

-- ============================================================
-- END OF DOWN MIGRATION
-- ============================================================
