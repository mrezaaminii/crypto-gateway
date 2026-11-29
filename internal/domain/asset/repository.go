package asset

import (
	"context"
	"errors"
)

var ErrUnknownAsset = errors.New("unknown asset")

type Repositry interface {
	Get(ctx context.Context, id string) (Asset, error)
}
