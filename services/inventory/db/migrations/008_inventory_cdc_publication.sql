-- +goose Up
CREATE PUBLICATION dbz_publication FOR TABLE inventory_outbox;

-- NOTE: the CDC role comes from the CNPG cluster; databases without it, such as tests, skip the grant.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'inventory_cdc') THEN
        GRANT SELECT ON inventory_outbox TO inventory_cdc;
    END IF;
END;
$$;
-- +goose StatementEnd

-- +goose Down
DROP PUBLICATION dbz_publication;
