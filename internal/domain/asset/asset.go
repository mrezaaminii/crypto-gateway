package asset

import "strings"

type Network string

type Asset struct {
    ID       string
    Symbol   string
    Network  Network
    Decimals int
    Contract string
    Enabled  bool
}

const (
	Bitcoin  Network = "bitcoin"
	Ethereum Network = "ethereum"
)

func (a Asset) IsNative() bool {
    return strings.TrimSpace(a.Contract) == ""
}
