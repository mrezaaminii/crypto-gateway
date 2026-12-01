package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/mrezaaminii/crypto-gateway/internal/app/query"
	"github.com/mrezaaminii/crypto-gateway/internal/domain/asset"
	"github.com/mrezaaminii/crypto-gateway/internal/domain/network"
	"github.com/mrezaaminii/crypto-gateway/internal/transport/http/response"
)

type BalanceHandler struct {
	getBalance *query.GetBalanceHandler
}

func NewBalanceHandler(
	getBalance *query.GetBalanceHandler,
) *BalanceHandler {
	return &BalanceHandler{
		getBalance: getBalance,
	}
}

func (h *BalanceHandler) GetBalance(
	w http.ResponseWriter,
	r *http.Request,
) {
	assetID, err := strconv.ParseInt(
		r.URL.Query().Get("asset_id"),
		10,
		64,
	)

	if err != nil || assetID <= 0 {
		response.WriteError(
			w,
			http.StatusBadRequest,
			"Invalid asset_id",
		)
		return
	}

	address := strings.TrimSpace(
		r.URL.Query().Get("address"),
	)

	if address == "" {
		response.WriteError(
			w,
			http.StatusBadRequest,
			"Address is required",
		)
		return
	}

	result, err := h.getBalance.Handle(
		r.Context(),
		query.GetBalance{
			AssetID: assetID,
			Address: address,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, asset.ErrUnknownAsset):
			response.WriteError(
				w,
				http.StatusNotFound,
				"Asset not found",
			)

		case errors.Is(err, asset.ErrDisabledAsset):
			response.WriteError(
				w,
				http.StatusConflict,
				"Asset is disabled",
			)

		case errors.Is(err, network.ErrDisabledNetwork):
			response.WriteError(
				w,
				http.StatusConflict,
				"Network is disabled",
			)

		default:
			log.Printf("Get balance failed: %v", err)

			response.WriteError(
				w,
				http.StatusInternalServerError,
				"Failed to retrieve balance",
			)
		}

		return
	}

	response.WriteJSON(w, http.StatusOK, map[string]any{
		"asset_id":   result.Asset.ID,
		"symbol":     result.Asset.Symbol,
		"network_id": result.Asset.NetworkID,
		"address":    result.Address,
		"balance":    result.Amount.String(result.Asset.Decimals),
	})
}
