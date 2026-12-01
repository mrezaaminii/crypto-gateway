package query

import (
	"context"
	"fmt"

	"github.com/mrezaaminii/crypto-gateway/internal/chain"
	"github.com/mrezaaminii/crypto-gateway/internal/domain/asset"
	"github.com/mrezaaminii/crypto-gateway/internal/domain/network"
)

type GetBalance struct {
	AssetID int64
	Address string
}

type BalanceResult struct {
	Asset   asset.Asset
	Amount  asset.Amount
	Address string
}

type GetBalanceHandler struct {
	assets   asset.Repository
	networks network.Repository
	chains   *chain.Registry
}

func NewGetBalanceHandler(
	assets asset.Repository,
	networks network.Repository,
	chains *chain.Registry,
) *GetBalanceHandler {
	return &GetBalanceHandler{
		assets:   assets,
		networks: networks,
		chains:   chains,
	}
}

func (h *GetBalanceHandler) Handle(
	ctx context.Context,
	q GetBalance,
) (BalanceResult, error) {
	a, err := h.assets.GetByID(ctx, q.AssetID)
	if err != nil {
		return BalanceResult{}, err
	}

	if !a.Enabled {
		return BalanceResult{}, fmt.Errorf(
			"%w: %s", asset.ErrDisabledAsset, a.Slug,
		)
	}

	n, err := h.networks.GetByID(ctx, a.NetworkID)
	if err != nil {
		return BalanceResult{}, err
	}

	if !n.Enabled {
		return BalanceResult{}, fmt.Errorf(
			"%w: %s", network.ErrDisabledNetwork, n.Slug,
		)
	}

	c, err := h.chains.For(n.ID)
	if err != nil {
		return BalanceResult{}, err
	}

	amount, err := c.Balance(ctx, a, q.Address)
	if err != nil {
		return BalanceResult{}, err
	}

	return BalanceResult{
		Asset:   a,
		Amount:  amount,
		Address: q.Address,
	}, nil
}
