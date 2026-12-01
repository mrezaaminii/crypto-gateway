package chain

import "errors"

var (
	ErrInvalidAddress = errors.New("invalid blockchain address")
	ErrInvalidAmount  = errors.New("invalid amount")
	ErrRPCUnavailable = errors.New("blockchain RPC unavailable")
)
