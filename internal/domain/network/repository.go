package network

import (
	"context"
	"errors"
)

var (
	ErrUnknownNetwork  = errors.New("unknown network")
	ErrDisabledNetwork = errors.New("network is disabled")
)

type Repository interface {
	GetByID(ctx context.Context, id int64) (Network, error)
	GetBySlug(ctx context.Context, slug string) (Network, error)
	GetEnabled(ctx context.Context) ([]Network, error)
}
