package query

import (
	"context"
	"errors"
	"testing"

	"github.com/mrezaaminii/crypto-gateway/internal/chain"
	"github.com/mrezaaminii/crypto-gateway/internal/domain/asset"
	"github.com/mrezaaminii/crypto-gateway/internal/domain/network"
)

type fakeChain struct {
	balance asset.Amount
}

func (f fakeChain) Balance(
	ctx context.Context,
	a asset.Asset,
	address string,
) (asset.Amount, error) {
	return f.balance, nil
}

func (f fakeChain) EstimateFee(
	ctx context.Context,
	req chain.TransferRequest,
) (chain.Fee, error) {
	return chain.Fee{}, nil
}

func (f fakeChain) Transfer(
	ctx context.Context,
	req chain.TransferRequest,
) (string, error) {
	return "", nil
}

func (f fakeChain) Close() {}

type fakeAssetRepository struct {
	asset asset.Asset
}

func (f fakeAssetRepository) GetByID(
	ctx context.Context,
	id int64,
) (asset.Asset, error) {
	if f.asset.ID != id {
		return asset.Asset{}, asset.ErrUnknownAsset
	}

	return f.asset, nil
}

func (f fakeAssetRepository) GetBySlug(
	ctx context.Context,
	slug string,
) (asset.Asset, error) {
	if f.asset.Slug != slug {
		return asset.Asset{}, asset.ErrUnknownAsset
	}

	return f.asset, nil
}

type fakeNetworkRepository struct {
	network network.Network
}

func (f fakeNetworkRepository) GetByID(
	ctx context.Context,
	id int64,
) (network.Network, error) {
	if f.network.ID != id {
		return network.Network{}, network.ErrUnknownNetwork
	}

	return f.network, nil
}

func (f fakeNetworkRepository) GetBySlug(
	ctx context.Context,
	slug string,
) (network.Network, error) {
	if f.network.Slug != slug {
		return network.Network{}, network.ErrUnknownNetwork
	}

	return f.network, nil
}

func (f fakeNetworkRepository) GetEnabled(
	ctx context.Context,
) ([]network.Network, error) {
	if !f.network.Enabled {
		return []network.Network{}, nil
	}

	return []network.Network{f.network}, nil
}

func TestGetBalance_Handle(t *testing.T) {
	want, err := asset.ParseAmount("1.5", 18)

	if err != nil {
		t.Fatal(err)
	}

	h := NewGetBalanceHandler(
		newTestAssetRepository(),
		newTestNetworkRepository(),
		newTestRegistry(want),
	)

	got, err := h.Handle(context.Background(), GetBalance{
		AssetID: 1,
		Address: "0xfFf9976782d46CC05630D1f6eBAb18b2324d6B14",
	})

	if err != nil {
		t.Fatalf("Handle: %v", err)
	}

	if got.Amount.String(18) != "1.5" {
		t.Errorf("amount = %s, want 1.5", got.Amount.String(18))
	}

	if got.Asset.ID != 1 {
		t.Errorf("asset ID = %d, want 1", got.Asset.ID)
	}
}

func TestGetBalance_UnknownAsset(t *testing.T) {
	h := NewGetBalanceHandler(
		newTestAssetRepository(),
		newTestNetworkRepository(),
		newTestRegistry(asset.Amount{}),
	)

	_, err := h.Handle(context.Background(), GetBalance{
		AssetID: 999,
		Address: "0x...",
	})

	if !errors.Is(err, asset.ErrUnknownAsset) {
		t.Fatalf("err = %v, want ErrUnknownAsset", err)
	}
}

func TestGetBalance_DisabledAsset(t *testing.T) {
	assets := newTestAssetRepository()
	assets.asset.Enabled = false

	h := NewGetBalanceHandler(
		assets,
		newTestNetworkRepository(),
		newTestRegistry(asset.Amount{}),
	)

	_, err := h.Handle(context.Background(), GetBalance{
		AssetID: 1,
		Address: "0x...",
	})

	if !errors.Is(err, asset.ErrDisabledAsset) {
		t.Fatalf("err = %v, want ErrDisabledAsset", err)
	}
}

func TestGetBalance_DisabledNetwork(t *testing.T) {
	networks := newTestNetworkRepository()
	networks.network.Enabled = false

	h := NewGetBalanceHandler(
		newTestAssetRepository(),
		networks,
		newTestRegistry(asset.Amount{}),
	)

	_, err := h.Handle(context.Background(), GetBalance{
		AssetID: 1,
		Address: "0x...",
	})

	if !errors.Is(err, network.ErrDisabledNetwork) {
		t.Fatalf("err = %v, want ErrDisabledNetwork", err)
	}
}

func newTestAssetRepository() fakeAssetRepository {
	return fakeAssetRepository{
		asset: asset.Asset{
			ID:        1,
			Slug:      "eth-sepolia",
			Symbol:    "ETH",
			NetworkID: 1,
			Decimals:  18,
			Enabled:   true,
		},
	}
}

func newTestNetworkRepository() fakeNetworkRepository {
	chainID := int64(11155111)

	return fakeNetworkRepository{
		network: network.Network{
			ID:                    1,
			Slug:                  "ethereum-sepolia",
			Name:                  "Ethereum Sepolia",
			Family:                "evm",
			ChainID:               &chainID,
			IsTestnet:             true,
			RequiredConfirmations: 12,
			Enabled:               true,
		},
	}
}

func newTestRegistry(balance asset.Amount) *chain.Registry {
	r := chain.NewRegistry()

	r.Register(1, fakeChain{
		balance: balance,
	})

	return r
}
