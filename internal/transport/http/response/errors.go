package response

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/mrezaaminii/crypto-gateway/internal/chain"
	"github.com/mrezaaminii/crypto-gateway/internal/domain/asset"
	"github.com/mrezaaminii/crypto-gateway/internal/domain/network"
)

func HandleError(w http.ResponseWriter, err error) {
	switch {

	case errors.Is(err, asset.ErrUnknownAsset):
		WriteError(
			w,
			http.StatusNotFound,
			"ASSET_NOT_FOUND",
			"Asset not found",
		)

	case errors.Is(err, asset.ErrDisabledAsset):
		WriteError(
			w,
			http.StatusConflict,
			"ASSET_DISABLED",
			"Asset is disabled",
		)

	case errors.Is(err, network.ErrUnknownNetwork):
		WriteError(
			w,
			http.StatusNotFound,
			"NETWORK_NOT_FOUND",
			"Network not found",
		)

	case errors.Is(err, network.ErrDisabledNetwork):
		WriteError(
			w,
			http.StatusConflict,
			"NETWORK_DISABLED",
			"Network is disabled",
		)

	case errors.Is(err, chain.ErrInvalidAddress):
		WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_ADDRESS",
			"Invalid blockchain address",
		)

	case errors.Is(err, chain.ErrInvalidAmount):
		WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_AMOUNT",
			"Invalid amount",
		)

	case errors.Is(err, chain.ErrUnsupportedNetwork):
		WriteError(
			w,
			http.StatusServiceUnavailable,
			"UNSUPPORTED_NETWORK",
			"Blockchain network is unavailable",
		)

	case errors.Is(err, context.DeadlineExceeded):
		WriteError(
			w,
			http.StatusGatewayTimeout,
			"REQUEST_TIMEOUT",
			"Request timed out",
		)

	case errors.Is(err, context.Canceled):
		return

	case errors.Is(err, chain.ErrRPCUnavailable):
		log.Printf("Blockchain RPC error: %v", err)

		WriteError(
			w,
			http.StatusServiceUnavailable,
			"RPC_UNAVAILABLE",
			"Blockchain service is unavailable",
		)

	default:
		log.Printf("Unexpected application error: %v", err)

		WriteError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"An unexpected error occurred",
		)
	}
}
