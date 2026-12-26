SELECT ensure_trigger('card_tag', 'trg_card_tag_sanitize_name', $ddl$
CREATE TRIGGER trg_card_tag_sanitize_name
BEFORE INSERT OR UPDATE OF name ON card_tag
FOR EACH ROW EXECUTE FUNCTION sanitize_card_tag_name();
$ddl$);
