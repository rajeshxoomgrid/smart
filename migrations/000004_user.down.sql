
-- ============================================================
-- DROP USER TABLE
-- DOWN MIGRATION
-- ============================================================


-- 1. DROP INDEXES

DROP INDEX IF EXISTS uix_user_employee_active;

DROP INDEX IF EXISTS uix_user_email_active;

DROP INDEX IF EXISTS idx_user_active;

-- Supporting composite index, if created
DROP INDEX IF EXISTS uq_user_tenant_id_id;


-- 2. DROP TRIGGER

DROP TRIGGER IF EXISTS
    trg_update_user_updated_at
ON "user";


-- 3. DROP USER TABLE

DROP TABLE IF EXISTS "user" CASCADE;


-- 4. DROP FUNCTION (OPTIONAL)
-- Only if no other table uses this function.

-- DROP FUNCTION IF EXISTS update_updated_at_column();


-- ============================================================
-- END OF DOWN MIGRATION
-- ============================================================
