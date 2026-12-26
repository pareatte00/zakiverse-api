CREATE OR REPLACE FUNCTION sanitize_card_tag_name()
RETURNS TRIGGER AS $$
BEGIN
    NEW.name := LOWER(TRIM(REGEXP_REPLACE(NEW.name, '\s{2,}', ' ', 'g')));
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
