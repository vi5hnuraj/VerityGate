package config

// Gno.land chain identifiers.
const (
	MainnetChainID uint64 = 1
	TestnetChainID uint64 = 2
)

// Gno.land RPC endpoints.
const (
	MainnetRPC = "https://rpc.gno.land:443"
	TestnetRPC = "https://rpc.onyx.testnets.gno.land:443"
)

// Network describes a Gno.land network VerityGate can target.
type Network struct {
	Name        string
	ChainID     uint64
	RPCEndpoint string
	ExplorerURL string
}

// Mainnet is the production gnoland-1 network.
var Mainnet = Network{
	Name:        "gnoland-1",
	ChainID:     MainnetChainID,
	RPCEndpoint: MainnetRPC,
	ExplorerURL: "https://gno.land",
}

// Testnet is the onyx-1 network used for staging deployments.
var Testnet = Network{
	Name:        "onyx-1",
	ChainID:     TestnetChainID,
	RPCEndpoint: TestnetRPC,
	ExplorerURL: "https://testnet.gno.land",
}

// ByChainID resolves a network by its chain ID.
func ByChainID(chainID uint64) (Network, bool) {
	switch chainID {
	case MainnetChainID:
		return Mainnet, true
	case TestnetChainID:
		return Testnet, true
	default:
		return Network{}, false
	}
}
