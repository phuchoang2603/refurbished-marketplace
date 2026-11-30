-- +goose Up
CREATE PUBLICATION dbz_publication FOR TABLE products_outbox;

-- NOTE: the CDC role comes from the CNPG cluster; databases without it, such as tests, skip the grant.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'products_cdc') THEN
        GRANT SELECT ON products_outbox TO products_cdc;
    END IF;
END;
$$;
-- +goose StatementEnd

-- +goose Down
DROP PUBLICATION dbz_publication;
