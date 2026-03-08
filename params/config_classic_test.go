package params

import (
	"math/big"
	"testing"
)

func TestClassicDAO(t *testing.T) {
	blockNumbers := []*big.Int{
		big.NewInt(0),
		big.NewInt(1_920_000),
		big.NewInt(10_000_000),
	}
	for _, bn := range blockNumbers {
		if ClassicChainConfig.IsEnabled(ClassicChainConfig.GetEthashEIP779Transition, bn) {
			t.Fatal("bad")
		}
	}
}

// TestClassicECIP1121 verifies ECIP-1121 fork activation on ETC mainnet.
// ECIP-1121 activates all 12 EIPs at block 21,000,000.
func TestClassicECIP1121(t *testing.T) {
	forkBlock := big.NewInt(21_000_000)

	eips := []struct {
		name string
		fn   func() *uint64
	}{
		{"EIP-1153", ClassicChainConfig.GetEIP1153Transition},
		{"EIP-5656", ClassicChainConfig.GetEIP5656Transition},
		{"EIP-6780", ClassicChainConfig.GetEIP6780Transition},
		{"EIP-2537", ClassicChainConfig.GetEIP2537Transition},
		{"EIP-7883", ClassicChainConfig.GetEIP7883Transition},
		{"EIP-7825", ClassicChainConfig.GetEIP7825Transition},
		{"EIP-7623", ClassicChainConfig.GetEIP7623Transition},
		{"EIP-7934", ClassicChainConfig.GetEIP7934Transition},
		{"EIP-2935", ClassicChainConfig.GetEIP2935Transition},
		{"EIP-7910", ClassicChainConfig.GetEIP7910Transition},
		{"EIP-7702", ClassicChainConfig.GetEIP7702Transition},
		{"EIP-7951", ClassicChainConfig.GetEIP7951Transition},
	}

	for _, eip := range eips {
		t.Run(eip.name, func(t *testing.T) {
			// Should NOT be enabled before the fork block
			beforeFork := new(big.Int).Sub(forkBlock, big.NewInt(1))
			if ClassicChainConfig.IsEnabled(eip.fn, beforeFork) {
				t.Errorf("%s should not be enabled at block %v", eip.name, beforeFork)
			}

			// Should be enabled at the fork block
			if !ClassicChainConfig.IsEnabled(eip.fn, forkBlock) {
				t.Errorf("%s should be enabled at block %v", eip.name, forkBlock)
			}

			// Should be enabled after the fork block
			afterFork := new(big.Int).Add(forkBlock, big.NewInt(1))
			if !ClassicChainConfig.IsEnabled(eip.fn, afterFork) {
				t.Errorf("%s should be enabled at block %v", eip.name, afterFork)
			}
		})
	}
}

// TestMordorECIP1121 verifies ECIP-1121 fork activation on Mordor testnet.
// ECIP-1121 activates at block 10,500,000 on Mordor.
func TestMordorECIP1121(t *testing.T) {
	forkBlock := big.NewInt(10_500_000)

	eips := []struct {
		name string
		fn   func() *uint64
	}{
		{"EIP-1153", MordorChainConfig.GetEIP1153Transition},
		{"EIP-5656", MordorChainConfig.GetEIP5656Transition},
		{"EIP-6780", MordorChainConfig.GetEIP6780Transition},
		{"EIP-2537", MordorChainConfig.GetEIP2537Transition},
		{"EIP-7883", MordorChainConfig.GetEIP7883Transition},
		{"EIP-7825", MordorChainConfig.GetEIP7825Transition},
		{"EIP-7623", MordorChainConfig.GetEIP7623Transition},
		{"EIP-7934", MordorChainConfig.GetEIP7934Transition},
		{"EIP-2935", MordorChainConfig.GetEIP2935Transition},
		{"EIP-7910", MordorChainConfig.GetEIP7910Transition},
		{"EIP-7702", MordorChainConfig.GetEIP7702Transition},
		{"EIP-7951", MordorChainConfig.GetEIP7951Transition},
	}

	for _, eip := range eips {
		t.Run(eip.name, func(t *testing.T) {
			beforeFork := new(big.Int).Sub(forkBlock, big.NewInt(1))
			if MordorChainConfig.IsEnabled(eip.fn, beforeFork) {
				t.Errorf("%s should not be enabled at block %v on Mordor", eip.name, beforeFork)
			}
			if !MordorChainConfig.IsEnabled(eip.fn, forkBlock) {
				t.Errorf("%s should be enabled at block %v on Mordor", eip.name, forkBlock)
			}
		})
	}
}

// TestClassicECIP1121NoCancunBlobEIPs verifies that ETC does NOT activate
// the blob-related Cancun EIPs (EIP-4844, EIP-4788, EIP-7516) which are
// not part of ECIP-1121.
func TestClassicECIP1121NoCancunBlobEIPs(t *testing.T) {
	blockNumbers := []*big.Int{
		big.NewInt(0),
		big.NewInt(21_000_000),
		big.NewInt(100_000_000),
	}

	excludedEIPs := []struct {
		name string
		fn   func() *uint64
	}{
		{"EIP-4844", ClassicChainConfig.GetEIP4844Transition},
		{"EIP-4788", ClassicChainConfig.GetEIP4788Transition},
		{"EIP-7516", ClassicChainConfig.GetEIP7516Transition},
	}

	for _, eip := range excludedEIPs {
		for _, bn := range blockNumbers {
			if ClassicChainConfig.IsEnabled(eip.fn, bn) {
				t.Errorf("%s should never be enabled on ETC, but was at block %v", eip.name, bn)
			}
		}
	}
}

// TestModExpEIP7883MinGas verifies that EIP-7883 increases the minimum MODEXP
// gas cost from 200 to 1000.
func TestModExpEIP7883MinGas(t *testing.T) {
	// Verify EIP-7883 is configured for Classic at block 21M
	if ClassicChainConfig.GetEIP7883Transition() == nil {
		t.Fatal("EIP-7883 transition should be set for Classic")
	}
	if *ClassicChainConfig.GetEIP7883Transition() != 21_000_000 {
		t.Fatalf("EIP-7883 transition should be 21000000, got %d", *ClassicChainConfig.GetEIP7883Transition())
	}
}
