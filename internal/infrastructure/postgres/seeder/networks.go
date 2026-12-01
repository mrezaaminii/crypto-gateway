package seeder

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func seedNetworks(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
        INSERT INTO networks (
            slug,
            name,
            family,
            chain_id,
            is_testnet,
            required_confirmations,
            enabled
        )
        VALUES (
            'ethereum-sepolia',
            'Ethereum Sepolia',
            'evm',
            11155111,
            TRUE,
            12,
            TRUE
        )
        ON CONFLICT (slug) DO NOTHING
    `)

	return err
}
