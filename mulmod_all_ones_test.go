// uint256: Fixed size 256-bit math library
// Copyright 2020 uint256 Authors
// SPDX-License-Identifier: BSD-3-Clause

package uint256

import (
	"math/big"
	"math/rand"
	"testing"
)

// TestMulModAllOnes checks MulMod modulo 2^256 - 1, the modulus of the high half in Solidity's mulDiv.
func TestMulModAllOnes(t *testing.T) {
	m := new(Int).SetAllOne()
	rng := rand.New(rand.NewSource(2))
	vals := []Int{{}, {1}, *m, {^uint64(1), ^uint64(0), ^uint64(0), ^uint64(0)}, {0, 0, 0, 1 << 63}}
	for k := 0; k < 200; k++ {
		vals = append(vals, Int{rng.Uint64(), rng.Uint64(), rng.Uint64(), rng.Uint64()})
	}
	for _, x := range vals {
		for _, y := range vals {
			want, _ := FromBig(new(big.Int).Mod(new(big.Int).Mul(x.ToBig(), y.ToBig()), m.ToBig()))
			if got := new(Int).MulMod(&x, &y, m); !got.Eq(want) {
				t.Fatalf("%x * %x: %x, want %x", &x, &y, got, want)
			}
		}
	}
}
