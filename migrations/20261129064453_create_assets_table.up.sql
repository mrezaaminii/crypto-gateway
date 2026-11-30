CREATE TABLE assets (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE,
    network_id BIGINT NOT NULL,
    symbol TEXT NOT NULL,
    decimals SMALLINT NOT NULL
        CHECK (decimals BETWEEN 0 AND 36),
    contract TEXT,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT assets_network_fk
        FOREIGN KEY (network_id)
        REFERENCES networks(id)
        ON DELETE RESTRICT
);

CREATE INDEX assets_network_id_idx
    ON assets(network_id);

CREATE UNIQUE INDEX assets_network_contract_unique
    ON assets(network_id, contract)
    WHERE contract IS NOT NULL;

CREATE UNIQUE INDEX assets_network_native_unique
    ON assets(network_id)
    WHERE contract IS NULL;