-- Creates a trigger only when the table does not already have one by that name.
-- Startup must not DROP/REPLACE an existing trigger: that locks a live table and
-- every request on it queues behind any slow query already running there.

CREATE OR REPLACE FUNCTION ensure_trigger(p_table regclass, p_name text, p_ddl text)
RETURNS void AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_trigger
        WHERE tgrelid = p_table AND tgname = p_name AND NOT tgisinternal
    ) THEN
        EXECUTE p_ddl;
    END IF;
END;
$$ LANGUAGE plpgsql;
