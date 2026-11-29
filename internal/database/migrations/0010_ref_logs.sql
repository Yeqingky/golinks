DROP INDEX IF EXISTS clicks_link_clicked_idx;
DROP INDEX IF EXISTS clicks_clicked_idx;

CREATE INDEX clicks_ref_clicked_idx ON clicks (clicked_at DESC, id DESC) WHERE referer <> '';
