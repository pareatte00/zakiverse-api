-- Idempotent seed of the two builtin roles. Runs on every server boot.
-- super_admin's name is force-restored each boot — the slug and is_super
-- flag cannot be edited via the admin UI either.
INSERT INTO role (slug, name, description, is_builtin, is_super) VALUES
    ('super_admin', 'Super Admin', 'Full system access. Cannot be deleted or renamed.', true, true),
    ('player',      'Player',      'Default role for newly registered accounts.',       true, false)
ON CONFLICT (slug) DO UPDATE SET
    is_builtin = EXCLUDED.is_builtin,
    is_super   = EXCLUDED.is_super,
    name       = CASE WHEN role.slug = 'super_admin' THEN EXCLUDED.name ELSE role.name END;
