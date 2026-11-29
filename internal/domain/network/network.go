package network

type Network struct {
	ID                    string
	Name                  string
	Family                string
	ChainID               *int64
	IsTestnet             bool
	RequiredConfirmations int
	Enabled               bool
}
