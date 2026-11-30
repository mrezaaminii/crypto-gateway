package asset

import "strings"

type Asset struct {
	ID        int64
	Slug      string
	Symbol    string
	NetworkID int64
	Decimals  int
	Contract  string
	Enabled   bool
}

func (a Asset) IsNative() bool {
	return strings.TrimSpace(a.Contract) == ""
}
