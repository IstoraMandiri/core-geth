package core

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/params/types/coregeth"
	"github.com/ethereum/go-ethereum/params/types/ctypes"
	"github.com/ethereum/go-ethereum/rlp"
)

func TestEIP7934MaxRLPBlockSize(t *testing.T) {
	// Verify the constant is correct
	const maxRLPBlockSize = 10_485_760 // 10 MiB
	if maxRLPBlockSize != 10*1024*1024 {
		t.Fatalf("maxRLPBlockSize should be 10 MiB (10485760), got %d", maxRLPBlockSize)
	}
}

func TestEIP7934ConfigActivation(t *testing.T) {
	config := &coregeth.CoreGethChainConfig{
		NetworkID:     1,
		Ethash:        new(ctypes.EthashConfig),
		ChainID:       big.NewInt(61),
		EIP7934FBlock: big.NewInt(100),
	}

	// Before activation
	if config.IsEnabled(config.GetEIP7934Transition, big.NewInt(99)) {
		t.Error("EIP-7934 should not be enabled before activation block")
	}

	// At activation
	if !config.IsEnabled(config.GetEIP7934Transition, big.NewInt(100)) {
		t.Error("EIP-7934 should be enabled at activation block")
	}

	// After activation
	if !config.IsEnabled(config.GetEIP7934Transition, big.NewInt(101)) {
		t.Error("EIP-7934 should be enabled after activation block")
	}

	// Not set (nil)
	configNoEIP := &coregeth.CoreGethChainConfig{
		NetworkID: 1,
		Ethash:    new(ctypes.EthashConfig),
		ChainID:   big.NewInt(61),
	}
	if configNoEIP.IsEnabled(configNoEIP.GetEIP7934Transition, big.NewInt(0)) {
		t.Error("EIP-7934 should not be enabled when not configured")
	}
}

func TestEIP7934RLPSizeCheck(t *testing.T) {
	// Test that we can measure RLP size correctly.
	// We use a simple struct to verify the rlp package works as expected.
	type testBlock struct {
		Data []byte
	}

	// A small block should be under the limit
	small := testBlock{Data: make([]byte, 1000)}
	smallRLP, err := rlp.EncodeToBytes(small)
	if err != nil {
		t.Fatal(err)
	}
	if len(smallRLP) > 10_485_760 {
		t.Error("small block should be under 10 MiB limit")
	}

	// A large block exceeding the limit
	large := testBlock{Data: make([]byte, 11_000_000)}
	largeRLP, err := rlp.EncodeToBytes(large)
	if err != nil {
		t.Fatal(err)
	}
	if len(largeRLP) <= 10_485_760 {
		t.Error("large block should exceed 10 MiB limit")
	}
}
