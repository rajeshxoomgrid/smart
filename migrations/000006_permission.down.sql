
-- =====================================================
-- DROP PERMISSION TABLE
-- =====================================================

BEGIN;

-- Drop trigger
DROP TRIGGER IF EXISTS trg_permission_updated_at
ON public.permission;

-- Drop table
DROP TABLE IF EXISTS public.permission;

-- Drop trigger function
DROP FUNCTION IF EXISTS public.set_permission_updated_at();

COMMIT;
