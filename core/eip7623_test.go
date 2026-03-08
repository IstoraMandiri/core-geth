package core

import (
	"testing"
)

func TestEIP7623CalldataFloor(t *testing.T) {
	tests := []struct {
		name        string
		data        []byte
		isEIP7623   bool
		expectedGas uint64
	}{
		{
			// No data, no EIP-7623 effect
			name:        "empty data without EIP-7623",
			data:        nil,
			isEIP7623:   false,
			expectedGas: 21000,
		},
		{
			// No data, EIP-7623 active but no calldata => floor = 21000, same as base
			name:        "empty data with EIP-7623",
			data:        nil,
			isEIP7623:   true,
			expectedGas: 21000,
		},
		{
			// 100 zero bytes without EIP-7623
			// gas = 21000 + 100*4 = 21400
			name:        "100 zero bytes without EIP-7623",
			data:        make([]byte, 100),
			isEIP7623:   false,
			expectedGas: 21400,
		},
		{
			// 100 zero bytes with EIP-7623
			// normal gas = 21000 + 100*4 = 21400
			// tokens = 0*4 + 100 = 100
			// floor = 21000 + 100*10 = 22000
			// result = max(21400, 22000) = 22000
			name:        "100 zero bytes with EIP-7623",
			data:        make([]byte, 100),
			isEIP7623:   true,
			expectedGas: 22000,
		},
		{
			// 100 non-zero bytes without EIP-7623 (post-EIP-2028: 16 gas per non-zero byte)
			// gas = 21000 + 100*16 = 22600
			name:        "100 non-zero bytes without EIP-7623",
			data:        makeNonZeroBytes(100),
			isEIP7623:   false,
			expectedGas: 22600,
		},
		{
			// 100 non-zero bytes with EIP-7623 (post-EIP-2028: 16 gas per non-zero byte)
			// normal gas = 21000 + 100*16 = 22600
			// tokens = 100*4 + 0 = 400
			// floor = 21000 + 400*10 = 25000
			// result = max(22600, 25000) = 25000
			name:        "100 non-zero bytes with EIP-7623",
			data:        makeNonZeroBytes(100),
			isEIP7623:   true,
			expectedGas: 25000,
		},
		{
			// Mixed: 50 non-zero + 50 zero bytes
			// normal gas = 21000 + 50*16 + 50*4 = 21000 + 800 + 200 = 22000
			// tokens = 50*4 + 50 = 250
			// floor = 21000 + 250*10 = 23500
			// result = max(22000, 23500) = 23500
			name:        "50 non-zero + 50 zero bytes with EIP-7623",
			data:        makeMixedBytes(50, 50),
			isEIP7623:   true,
			expectedGas: 23500,
		},
		{
			// Small calldata: 1 non-zero byte
			// normal gas = 21000 + 1*16 = 21016
			// tokens = 1*4 + 0 = 4
			// floor = 21000 + 4*10 = 21040
			// result = max(21016, 21040) = 21040
			name:        "1 non-zero byte with EIP-7623",
			data:        []byte{0xff},
			isEIP7623:   true,
			expectedGas: 21040,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gas, err := IntrinsicGas(tt.data, nil, false, true, true, false, tt.isEIP7623)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gas != tt.expectedGas {
				t.Errorf("expected gas %d, got %d", tt.expectedGas, gas)
			}
		})
	}
}

// makeNonZeroBytes creates a byte slice filled with 0xFF.
func makeNonZeroBytes(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = 0xFF
	}
	return b
}

// makeMixedBytes creates a byte slice with `nz` non-zero bytes followed by `z` zero bytes.
func makeMixedBytes(nz, z int) []byte {
	b := make([]byte, nz+z)
	for i := 0; i < nz; i++ {
		b[i] = 0xFF
	}
	return b
}
