package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/mrezaaminii/crypto-gateway/internal/domain/asset"
)

type fakeChain struct{}

func (fakeChain) Balance(
	ctx context.Context,
	a asset.Asset,
	address string,
) (asset.Amount, error) {
	return asset.Amount{}, nil
}

func (fakeChain) EstimateFee(
	ctx context.Context,
	req TransferRequest,
) (Fee, error) {
	return Fee{}, nil
}

func (fakeChain) Transfer(
	ctx context.Context,
	req TransferRequest,
) (string, error) {
	return "", nil
}

func (fakeChain) Close() {}

func TestRegistry(t *testing.T) {
	const (
		registeredNetworkID   int64 = 1
		unregisteredNetworkID int64 = 2
	)

	r := NewRegistry()

	r.Register(registeredNetworkID, fakeChain{})

	_, err := r.For(registeredNetworkID)

	if err != nil {
		t.Fatalf("expected registered adapter, got error: %v", err)
	}

	_, err = r.For(unregisteredNetworkID)

	if !errors.Is(err, ErrUnsupportedNetwork) {
		t.Fatalf("expected ErrUnsupportedNetwork, got: %v", err)
	}
}
