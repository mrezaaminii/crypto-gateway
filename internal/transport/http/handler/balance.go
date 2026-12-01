package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/mrezaaminii/crypto-gateway/internal/app/query"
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
			"INVALID_ASSET_ID",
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
			"ADDRESS_REQUIRED",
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
		response.HandleError(w, err)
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
