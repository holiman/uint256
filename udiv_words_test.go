// uint256: Fixed size 256-bit math library
// Copyright 2020 uint256 Authors
// SPDX-License-Identifier: BSD-3-Clause

package uint256

import (
	"math/big"
	"math/rand"
	"testing"
)

// TestDivZeroHighWords divides dividends of one to four words by divisors of one and two words.
func TestDivZeroHighWords(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	word := func(n int) Int {
		var x Int
		for i := 0; i < n; i++ {
			x[i] = rng.Uint64() >> uint(rng.Intn(64))
		}
		if n > 0 && x[n-1] == 0 {
			x[n-1] = 1
		}
		return x
	}
	for k := 0; k < 20000; k++ {
		x, y := word(1+rng.Intn(4)), word(1+rng.Intn(2))
		if y.IsZero() {
			continue
		}
		want, _ := FromBig(new(big.Int).Quo(x.ToBig(), y.ToBig()))
		if got := new(Int).Div(&x, &y); !got.Eq(want) {
			t.Fatalf("%x / %x: %x, want %x", &x, &y, got, want)
		}
	}
}
