package seeder

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Run(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)

	if err != nil {
		return fmt.Errorf("begin seed transaction: %w", err)
	}

	defer tx.Rollback(ctx)

	if err := seedNetworks(ctx, tx); err != nil {
		return fmt.Errorf("seed networks: %w", err)
	}

	if err := seedAssets(ctx, tx); err != nil {
		return fmt.Errorf("seed assets: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit seed transaction: %w", err)
	}

	return nil
}
