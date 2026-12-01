package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mrezaaminii/crypto-gateway/internal/domain/asset"
)

var _ asset.Repository = (*AssetRepository)(nil)

type AssetRepository struct {
	pool *pgxpool.Pool
}

func NewAssetRepository(pool *pgxpool.Pool) *AssetRepository {
	return &AssetRepository{pool: pool}
}

func (r *AssetRepository) GetByID(
	ctx context.Context,
	id int64,
) (asset.Asset, error) {
	var a asset.Asset

	err := r.pool.QueryRow(ctx, `
        SELECT id, slug, symbol, network_id,
               decimals, COALESCE(contract, ''), enabled
        FROM assets
        WHERE id = $1
    `, id).Scan(
		&a.ID,
		&a.Slug,
		&a.Symbol,
		&a.NetworkID,
		&a.Decimals,
		&a.Contract,
		&a.Enabled,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return asset.Asset{}, fmt.Errorf(
			"%w: %d", asset.ErrUnknownAsset, id,
		)
	}

	if err != nil {
		return asset.Asset{}, fmt.Errorf(
			"get asset by ID: %w", err,
		)
	}

	return a, nil
}

func (r *AssetRepository) GetBySlug(
	ctx context.Context,
	slug string,
) (asset.Asset, error) {
	var a asset.Asset

	err := r.pool.QueryRow(ctx, `
        SELECT id, slug, symbol, network_id,
               decimals, COALESCE(contract, ''), enabled
        FROM assets
        WHERE slug = $1
    `, slug).Scan(
		&a.ID,
		&a.Slug,
		&a.Symbol,
		&a.NetworkID,
		&a.Decimals,
		&a.Contract,
		&a.Enabled,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return asset.Asset{}, fmt.Errorf(
			"%w: %s", asset.ErrUnknownAsset, slug,
		)
	}

	if err != nil {
		return asset.Asset{}, fmt.Errorf(
			"get asset by slug: %w", err,
		)
	}

	return a, nil
}
