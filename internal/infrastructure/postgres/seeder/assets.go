package seeder

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func seedAssets(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
        INSERT INTO assets (
            slug,
            network_id,
            symbol,
            decimals,
            contract,
            enabled
        )
        VALUES (
            'ethereum-sepolia',
            (
                SELECT id
                FROM networks
                WHERE slug = 'ethereum-sepolia'
            ),
            'ETH',
            18,
            NULL,
            TRUE
        )
        ON CONFLICT (slug) DO NOTHING
    `)

	return err
}
