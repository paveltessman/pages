-- +goose Up
-- +goose StatementBegin
CREATE TRIGGER delete_page_dependencies BEFORE DELETE ON pages
BEGIN
    DELETE FROM site_settings WHERE main_page_id = OLD.id;
    DELETE FROM page_versions WHERE page_id = OLD.id;
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER delete_page_dependencies;
