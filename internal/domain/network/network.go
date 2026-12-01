package network

type Network struct {
	ID                    int64
	Slug                  string
	Name                  string
	Family                string
	ChainID               *int64
	IsTestnet             bool
	RequiredConfirmations int
	Enabled               bool
}
