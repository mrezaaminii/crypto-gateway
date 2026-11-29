package postgres

import (
    "context"
    "errors"
    "fmt"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/mrezaaminii/crypto-gateway/internal/domain/network"
)

type NetworkRepository struct {
    pool *pgxpool.Pool
}

func NewNetworkRepository(pool *pgxpool.Pool) *NetworkRepository {
    return &NetworkRepository{pool: pool}
}

func (r *NetworkRepository) Get(
    ctx context.Context,
    id string,
) (network.Network, error) {
    var n network.Network

    err := r.pool.QueryRow(ctx, `
        SELECT
            id,
            name,
            family,
            chain_id,
            is_testnet,
            required_confirmations,
            enabled
        FROM networks
        WHERE id = $1
    `, id).Scan(
        &n.ID,
        &n.Name,
        &n.Family,
        &n.ChainID,
        &n.IsTestnet,
        &n.RequiredConfirmations,
        &n.Enabled,
    )

    if errors.Is(err, pgx.ErrNoRows) {
        return network.Network{}, fmt.Errorf(
            "%w: %q", network.ErrUnknownNetwork, id,
        )
    }

    if err != nil {
        return network.Network{}, fmt.Errorf(
            "get network: %w", err,
        )
    }

    return n, nil
}