
-- ============================================================
-- DROP USER DEPARTMENT
-- DOWN MIGRATION
-- ============================================================


-- 1. DROP UPDATED_AT TRIGGER

DROP TRIGGER IF EXISTS
    trg_update_user_department_updated_at
ON user_department;


-- 2. DROP USER DEPARTMENT TABLE
-- Its indexes and foreign keys are automatically removed.

DROP TABLE IF EXISTS user_department;


-- 3. DROP SUPPORTING INDEX
-- Created specifically for the composite foreign key.

DROP INDEX IF EXISTS
    uq_department_master_tenant_id_id;


-- ============================================================
-- END OF DOWN MIGRATION
-- ============================================================
