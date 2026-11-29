package network

import (
	"context"
	"errors"
)

var ErrUnknownNetwork = errors.New("unknown network")

type Repositry interface {
	Get(ctx context.Context, id string) (Network, error)
	GetEnabled(ctx context.Context) ([]Network, error)
}
