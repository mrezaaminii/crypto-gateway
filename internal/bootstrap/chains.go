package bootstrap

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/mrezaaminii/crypto-gateway/internal/chain"
	"github.com/mrezaaminii/crypto-gateway/internal/chain/factory"
	"github.com/mrezaaminii/crypto-gateway/internal/domain/network"
)

func InitializeChains(
	ctx context.Context,
	networks network.Repository,
) (*chain.Registry, func(), error) {
	registry := chain.NewRegistry()

	enabledNetworks, err := networks.GetEnabled(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf(
			"get enabled networks: %w", err,
		)
	}

	adapters := make([]chain.Chain, 0, len(enabledNetworks))

	cleanup := func() {
		for _, adapter := range adapters {
			adapter.Close()
		}
	}

	for _, n := range enabledNetworks {
		key := "RPC_" + strings.ToUpper(
			strings.ReplaceAll(n.Slug, "-", "_"),
		)

		rpcURL := strings.TrimSpace(os.Getenv(key))

		if rpcURL == "" {
			cleanup()

			return nil, nil, fmt.Errorf(
				"missing RPC configuration: %s", key,
			)
		}

		adapter, err := factory.New(ctx, n, rpcURL)

		if err != nil {
			cleanup()

			return nil, nil, fmt.Errorf(
				"initialize network %s: %w", n.Slug, err,
			)
		}

		adapters = append(adapters, adapter)

		registry.Register(
			n.ID,
			adapter,
		)
	}

	return registry, cleanup, nil
}
