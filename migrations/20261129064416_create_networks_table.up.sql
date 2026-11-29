CREATE TABLE networks (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    family TEXT NOT NULL,
    chain_id BIGINT,
    is_testnet BOOLEAN NOT NULL DEFAULT FALSE,
    required_confirmations INTEGER NOT NULL
        CHECK (required_confirmations > 0),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (chain_id IS NULL OR chain_id > 0),
    CHECK (family <> 'evm' OR chain_id IS NOT NULL)
);

CREATE UNIQUE INDEX networks_evm_chain_id_uniq
    ON networks (chain_id)
    WHERE family = 'evm';