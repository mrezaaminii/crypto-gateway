package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mrezaaminii/crypto-gateway/internal/domain/network"
)

var _ network.Repository = (*NetworkRepository)(nil)

type NetworkRepository struct {
	pool *pgxpool.Pool
}

func NewNetworkRepository(pool *pgxpool.Pool) *NetworkRepository {
	return &NetworkRepository{pool: pool}
}

func (r *NetworkRepository) GetByID(
	ctx context.Context,
	id int64,
) (network.Network, error) {
	var n network.Network

	err := r.pool.QueryRow(ctx, `
        SELECT
            id,
			slug,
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
		&n.Slug,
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

func (r *NetworkRepository) GetBySlug(
	ctx context.Context,
	slug string,
) (network.Network, error) {
	var n network.Network

	err := r.pool.QueryRow(ctx, `
        SELECT
            id,
			slug,
            name,
            family,
            chain_id,
            is_testnet,
            required_confirmations,
            enabled
        FROM networks
        WHERE slug = $1
    `, slug).Scan(
		&n.ID,
		&n.Slug,
		&n.Name,
		&n.Family,
		&n.ChainID,
		&n.IsTestnet,
		&n.RequiredConfirmations,
		&n.Enabled,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return network.Network{}, fmt.Errorf(
			"%w: %s", network.ErrUnknownNetwork, slug,
		)
	}

	if err != nil {
		return network.Network{}, fmt.Errorf(
			"get asset by slug: %w", err,
		)
	}

	return n, nil
}

func (r *NetworkRepository) GetEnabled(
	ctx context.Context,
) ([]network.Network, error) {
	rows, err := r.pool.Query(ctx, `
        SELECT
            id,
            slug,
            name,
            family,
            chain_id,
            is_testnet,
            required_confirmations,
            enabled
        FROM networks
        WHERE enabled = TRUE
    `)

	if err != nil {
		return nil, fmt.Errorf("get enabled networks: %w", err)
	}

	defer rows.Close()

	networks := make([]network.Network, 0)

	for rows.Next() {
		var n network.Network

		err := rows.Scan(
			&n.ID,
			&n.Slug,
			&n.Name,
			&n.Family,
			&n.ChainID,
			&n.IsTestnet,
			&n.RequiredConfirmations,
			&n.Enabled,
		)

		if err != nil {
			return nil, fmt.Errorf("scan network: %w", err)
		}

		networks = append(networks, n)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate networks: %w", err)
	}

	return networks, nil
}
