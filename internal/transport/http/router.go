package http

import (
	"net/http"

	"github.com/mrezaaminii/crypto-gateway/internal/transport/http/handler"
)

func NewRouter(
	balanceHandler *handler.BalanceHandler,
) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET /api/v1/balance",
		balanceHandler.GetBalance,
	)

	return mux
}
