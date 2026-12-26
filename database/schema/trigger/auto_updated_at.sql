-- Scans the public schema and attaches `set_updated_at` BEFORE UPDATE trigger
-- to every table that has an `updated_at` column.
--
-- Idempotent: safe to re-run after adding new tables. A table that already has
-- the trigger is skipped, so a normal startup takes no table locks.
--
-- Run AFTER all table definitions are applied. Re-run after any schema change
-- that adds/removes tables with `updated_at`.

DO $$
DECLARE
    t record;
BEGIN
    FOR t IN
        SELECT c.table_name
        FROM information_schema.columns c
        JOIN information_schema.tables tbl
          ON tbl.table_schema = c.table_schema
         AND tbl.table_name   = c.table_name
        WHERE c.column_name   = 'updated_at'
          AND c.table_schema  = 'public'
          AND tbl.table_type  = 'BASE TABLE'
    LOOP
        PERFORM ensure_trigger(
            format('public.%I', t.table_name)::regclass,
            'set_updated_at',
            format(
                'CREATE TRIGGER set_updated_at BEFORE UPDATE ON public.%I ' ||
                'FOR EACH ROW EXECUTE FUNCTION set_updated_at();',
                t.table_name
            )
        );
    END LOOP;
END
$$;
