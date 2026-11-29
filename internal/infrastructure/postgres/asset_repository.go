package postgres

import (
    "context"
    "errors"
    "fmt"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/mrezaaminii/crypto-gateway/internal/domain/asset"
)

type AssetRepository struct {
    pool *pgxpool.Pool
}

func NewAssetRepository(pool *pgxpool.Pool) *AssetRepository {
    return &AssetRepository{pool: pool}
}

func (r *AssetRepository) Get(
    ctx context.Context,
    id string,
) (asset.Asset, error) {
    var a asset.Asset

    err := r.pool.QueryRow(ctx, `
        SELECT
            id,
            symbol,
            network,
            decimals,
            COALESCE(contract, ''),
            enabled
        FROM assets
        WHERE id = $1
    `, id).Scan(
        &a.ID,
        &a.Symbol,
        &a.Network,
        &a.Decimals,
        &a.Contract,
        &a.Enabled,
    )

    if errors.Is(err, pgx.ErrNoRows) {
        return asset.Asset{}, fmt.Errorf(
            "%w: %q", asset.ErrUnknownAsset, id,
        )
    }

    if err != nil {
        return asset.Asset{}, fmt.Errorf(
            "get asset: %w", err,
        )
    }

    return a, nil
}