package asset

import (
	"context"
	"errors"
)

var (
	ErrUnknownAsset  = errors.New("unknown asset")
	ErrDisabledAsset = errors.New("asset is disabled")
)

type Repository interface {
	GetByID(ctx context.Context, id int64) (Asset, error)
	GetBySlug(ctx context.Context, slug string) (Asset, error)
}
