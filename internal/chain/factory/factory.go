package factory

import (
	"context"
	"fmt"
	"math/big"

	"github.com/mrezaaminii/crypto-gateway/internal/chain"
	"github.com/mrezaaminii/crypto-gateway/internal/chain/evm"
	"github.com/mrezaaminii/crypto-gateway/internal/domain/network"
)

func New(
	ctx context.Context,
	n network.Network,
	rpcURL string,
) (chain.Chain, error) {
	switch n.Family {
	case "evm":
		return newEVM(ctx, n, rpcURL)

	default:
		return nil, fmt.Errorf(
			"unsupported network family: %s", n.Family,
		)
	}
}

func newEVM(
	ctx context.Context,
	n network.Network,
	rpcURL string,
) (chain.Chain, error) {
	if n.ChainID == nil {
		return nil, fmt.Errorf(
			"missing chain ID for network %s", n.Slug,
		)
	}

	adapter, err := evm.New(ctx, rpcURL)

	if err != nil {
		return nil, err
	}

	chainID, err := adapter.ChainID(ctx)

	if err != nil {
		adapter.Close()
		return nil, err
	}

	if chainID.Cmp(big.NewInt(*n.ChainID)) != 0 {
		adapter.Close()

		return nil, fmt.Errorf(
			"RPC chain ID mismatch for network %s", n.Slug,
		)
	}

	return adapter, nil
}
