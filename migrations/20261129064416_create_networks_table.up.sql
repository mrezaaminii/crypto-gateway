CREATE TABLE networks (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    family TEXT NOT NULL,
    chain_id BIGINT,
    is_testnet BOOLEAN NOT NULL DEFAULT FALSE,
    required_confirmations INTEGER NOT NULL
        CHECK (required_confirmations > 0),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);