package config

import "testing"

func TestByChainID(t *testing.T) {
	mainnet, ok := ByChainID(MainnetChainID)
	if !ok {
		t.Fatal("expected mainnet to resolve")
	}
	if mainnet.Name != "gnoland-1" {
		t.Fatalf("unexpected mainnet name %q", mainnet.Name)
	}
	if mainnet.RPCEndpoint != MainnetRPC {
		t.Fatalf("unexpected mainnet RPC %q", mainnet.RPCEndpoint)
	}

	testnet, ok := ByChainID(TestnetChainID)
	if !ok {
		t.Fatal("expected testnet to resolve")
	}
	if testnet.Name != "onyx-1" {
		t.Fatalf("unexpected testnet name %q", testnet.Name)
	}

	if _, ok := ByChainID(999); ok {
		t.Fatal("expected unknown chain ID to fail")
	}
}

func TestNetworkExplorers(t *testing.T) {
	if Mainnet.ExplorerURL != "https://gno.land" {
		t.Fatalf("unexpected mainnet explorer %q", Mainnet.ExplorerURL)
	}
	if Testnet.ExplorerURL == "" {
		t.Fatal("expected a testnet explorer URL")
	}
}
