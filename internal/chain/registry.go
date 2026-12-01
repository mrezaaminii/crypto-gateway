package chain

import (
	"errors"
	"fmt"
)

var ErrUnsupportedNetwork = errors.New("unsupported network")

type Registry struct {
	chains map[int64]Chain
}

func NewRegistry() *Registry {
	return &Registry{
		chains: make(map[int64]Chain),
	}
}

func (r *Registry) Register(networkID int64, c Chain) {
	r.chains[networkID] = c
}

func (r *Registry) For(networkID int64) (Chain, error) {
	c, ok := r.chains[networkID]

	if !ok {
		return nil, fmt.Errorf(
			"%w: %d", ErrUnsupportedNetwork, networkID,
		)
	}

	return c, nil
}
