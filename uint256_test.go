// uint256: Fixed size 256-bit math library
// Copyright 2018-2020 uint256 Authors
// SPDX-License-Identifier: BSD-3-Clause

package uint256

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"math"
	"math/big"
	"testing"
)

func checkOverflow(b *big.Int, f *Int, overflow bool) error {
	max := big.NewInt(0).SetBytes(hex2Bytes("ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"))
	shouldOverflow := b.Cmp(max) > 0
	if overflow != shouldOverflow {
		return fmt.Errorf("Overflow should be %v, was %v\nf= %x\nb= %x\b", shouldOverflow, overflow, f, b)
	}
	return nil
}

func randNums() (*big.Int, *Int) {
	//How many bits? 0-256
	nbits, _ := rand.Int(rand.Reader, big.NewInt(257))
	//Max random value, a 130-bits integer, i.e 2^130
	max := new(big.Int)
	max.Exp(big.NewInt(2), big.NewInt(nbits.Int64()), nil)
	b, _ := rand.Int(rand.Reader, max)
	f, overflow := FromBig(b)
	if err := checkOverflow(b, f, overflow); err != nil {
		panic(err)
	}
	return b, f
}

func randHighNums() (*big.Int, *Int) {
	//How many bits? 0-256
	nbits := int64(256)
	//Max random value, a 130-bits integer, i.e 2^130
	max := new(big.Int)
	max.Exp(big.NewInt(2), big.NewInt(nbits), nil)
	//Generate cryptographically strong pseudo-random between 0 - max
	b, _ := rand.Int(rand.Reader, max)
	f, overflow := FromBig(b)
	if err := checkOverflow(b, f, overflow); err != nil {
		panic(err)
	}
	return b, f
}

func checkEq(b *big.Int, f *Int) bool {
	f2, _ := FromBig(b)
	return f.Eq(f2)
}

func requireEq(t *testing.T, exp *big.Int, got *Int, txt string) bool {
	expF, _ := FromBig(exp)
	if !expF.Eq(got) {
		t.Errorf("got %x expected %x: %v\n", got, expF, txt)
		return false
	}
	return true
}

func TestRandomSubOverflow(t *testing.T) {
	for i := 0; i < 10000; i++ {
		b, f1 := randNums()
		b2, f2 := randNums()
		f1a, f2a := f1.Clone(), f2.Clone()
		_, overflow := f1.SubOverflow(f1, f2)
		b.Sub(b, b2)

		// check overflow
		if have, want := overflow, b.Cmp(big.NewInt(0)) < 0; have != want {
			t.Fatalf("underflow should be %v, was %v\nf= %x\nb= %x\b", have, want, f1, b)
		}
		if eq := checkEq(b, f1); !eq {
			t.Fatalf("Expected equality:\nf1= %x\nf2= %x\n[ - ]==\nf= %x\nb= %x\n", f1a, f2a, f1, b)
		}
	}
}

func TestRandomMulOverflow(t *testing.T) {
	for i := 0; i < 10000; i++ {
		b, f1 := randNums()
		b2, f2 := randNums()

		f1a, f2a := f1.Clone(), f2.Clone()
		_, overflow := f1.MulOverflow(f1, f2)
		b.Mul(b, b2)
		if err := checkOverflow(b, f1, overflow); err != nil {
			t.Fatal(err)
		}
		if eq := checkEq(b, f1); !eq {
			t.Fatalf("Expected equality:\nf1= %x\nf2= %x\n[ - ]==\nf= %x\nb= %x\n", f1a, f2a, f1, b)
		}
	}
}

func set3Int(s1, s2, s3, d1, d2, d3 *Int) {
	d1.Set(s1)
	d2.Set(s2)
	d3.Set(s3)
}

func set3Big(s1, s2, s3, d1, d2, d3 *big.Int) {
	d1.Set(s1)
	d2.Set(s2)
	d3.Set(s3)
}

func runMulModCase(
	t *testing.T,
	tA, tB, tMod, b *big.Int,
	uA, uB, uMod, f *Int,
	labelA, labelB, labelMod string,

) {

	// Test MulMod
	b.Mod(b.Mul(tA, tB), tMod)
	f.MulMod(uA, uB, uMod)
	if !checkEq(b, f) {
		t.Fatalf("MulMod Expected equality:\n%s= 0x%x\n%s= 0x%x\n%s= 0x%x\n[ op ]==\nf = %x\nb = %x\n", labelA, uA, labelB, uB, labelMod, uMod, f, b)
	}

	// Test IMulMod
	f.Set(uA)
	f.IMulMod(uB, uMod)
	if !checkEq(b, f) {
		t.Fatalf("IMulMod Expected equality:\n%s= 0x%x\n%s= 0x%x\n%s= 0x%x\n[ op ]==\nf = %x\nb = %x\n", labelA, uA, labelB, uB, labelMod, uMod, f, b)
	}
}

func TestReciprocal3by2(t *testing.T) {
	check := func(d1, d0 uint64) {
		d := (&Int{d0, d1}).ToBig()
		numerator := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 192), big.NewInt(1))
		want := new(big.Int).Sub(numerator.Quo(numerator, d), new(big.Int).Lsh(big.NewInt(1), 64))
		if have := reciprocal3by2(d1, d0); have != want.Uint64() {
			t.Fatalf("reciprocal3by2(%x, %x) = %x, want %x", d1, d0, have, want)
		}
	}
	words := []uint64{0, 1, 1 << 63, 1<<63 + 1, ^uint64(0) - 1, ^uint64(0)}
	for _, d1 := range words {
		for _, d0 := range words {
			check(d1|1<<63, d0)
		}
	}
	check(0x80000001e18a683d, 0x9392ccfd43912ab4)
	check(0x80000c697f483929, 0xbaf2bb0a60500fc6)
	for i := 0; i < 10000; i++ {
		_, f := randNums()
		check(f[1]|1<<63, f[0])
	}
}

func TestRem4by3r(t *testing.T) {
	check := func(u3, u2, u1, u0, v2, v1, v0 uint64) {
		if (&Int{u1, u2, u3}).Cmp(&Int{v0, v1, v2}) >= 0 {
			return
		}
		w2, w1, w0 := rem4by3(u3, u2, u1, u0, v2, v1, v0)
		r2, r1, r0 := rem4by3r(u3, u2, u1, u0, v2, v1, v0, reciprocal3by2(v2, v1))
		if r2 != w2 || r1 != w1 || r0 != w0 {
			t.Fatalf("rem4by3r(%x %x %x %x / %x %x %x) = %x %x %x, want %x %x %x", u3, u2, u1, u0, v2, v1, v0, r2, r1, r0, w2, w1, w0)
		}
	}
	// Edge words reach the 2^64 - 1 digit and the add-back.
	words := []uint64{0, 1, 1 << 62, 1 << 63, ^uint64(0) - 1, ^uint64(0)}
	for _, u3 := range words {
		for _, u2 := range words {
			for _, u1 := range words {
				for _, u0 := range words {
					for _, v2 := range words {
						for _, v1 := range words {
							for _, v0 := range words {
								check(u3, u2, u1, u0, v2|1<<63, v1, v0)
							}
						}
					}
				}
			}
		}
	}
	for i := 0; i < 10000; i++ {
		_, u := randNums()
		_, v := randNums()
		check(u[3]&^(1<<63), u[2], u[1], u[0], v[2]|1<<63, v[1], v[0])
	}
}

func TestUdivrem512(t *testing.T) {
	toBig := func(p *[8]uint64) *big.Int {
		x := new(big.Int).Lsh((&Int{p[4], p[5], p[6], p[7]}).ToBig(), 256)
		return x.Add(x, (&Int{p[0], p[1], p[2], p[3]}).ToBig())
	}
	check := func(p [8]uint64, d *Int) {
		quot := p
		rem := udivrem512(new(Int).SetAllOne(), &quot, d)
		wantQuot, wantRem := new(big.Int).QuoRem(toBig(&p), d.ToBig(), new(big.Int))
		if toBig(&quot).Cmp(wantQuot) != 0 || rem.ToBig().Cmp(wantRem) != 0 {
			t.Fatalf("udivrem512(%x, %x) = %x, %x, want %x, %x", p, d, quot, rem, wantQuot, wantRem)
		}
		if d[3] == 0 && !umod512(new(Int), &p, d).Eq(rem) {
			t.Fatalf("umod512(%x, %x) != %x", p, d, rem)
		}
	}
	check([8]uint64{0, 0, 0, 1 << 63}, &Int{1, 0, 0, 1 << 63})                            // add-back
	check([8]uint64{0, 0, 1, ^uint64(0), ^uint64(0)}, &Int{0, 2, ^uint64(0), ^uint64(0)}) // 2^64 - 1 digit with a carry
	// Edge words reach the 2^64 - 1 digit and the add-back.
	words := []uint64{0, 1, 1 << 62, 1 << 63, ^uint64(0) - 1, ^uint64(0)}
	for i := 0; i < 200000; i++ {
		var (
			p   [8]uint64
			d   Int
			rnd [12]byte
		)
		if _, err := rand.Read(rnd[:]); err != nil {
			t.Fatal(err)
		}
		for j := range p {
			p[j] = words[int(rnd[j])%len(words)]
		}
		n := 1 + i%4
		for j := range d[:n] {
			d[j] = words[int(rnd[8+j])%len(words)]
		}
		if !d.IsZero() {
			check(p, &d)
		}
	}
	for i := 0; i < 10000; i++ {
		var p [8]uint64
		_, x := randNums()
		_, y := randNums()
		umul(x, y, &p)
		_, m := randNums()
		for n := 1; n <= 4; n++ {
			var d Int
			copy(d[:n], m[:n])
			d[n-1] |= 1
			check(p, &d)
		}
	}
}

func TestUsquare(t *testing.T) {
	check := func(x *Int) {
		var want, have [8]uint64
		umul(x, x, &want)
		usquare(x, &have)
		if have != want {
			t.Fatalf("usquare(%x)\nwant: %x\nhave: %x", x, want, have)
		}
	}
	words := []uint64{0, 1, 1 << 63, ^uint64(0)}
	for _, a := range words {
		for _, b := range words {
			for _, c := range words {
				for _, d := range words {
					check(&Int{a, b, c, d})
				}
			}
		}
	}
	for i := 0; i < 10000; i++ {
		_, f := randNums()
		check(f)
	}
}

func TestRandomMulMod(t *testing.T) {
	// Random tests (10,000 iterations) for both MulMod and IMulMod
	for i := 0; i < 10000; i++ {
		b1, f1 := randNums()
		b2, f2 := randNums()
		b3, f3 := randNums()
		b4, f4 := randNums()
		for b4.Cmp(big.NewInt(0)) == 0 {
			b4, f4 = randNums()
		}

		// Test MulMod
		f1.MulMod(f2, f3, f4)
		b1.Mod(big.NewInt(0).Mul(b2, b3), b4)
		if !checkEq(b1, f1) {
			t.Fatalf("Expected equality:\nf2= %x\nf3= %x\nf4= %x\n[ op ]==\nf = %x\nb = %x\n", f2, f3, f4, f1, b1)
		}

		// Test MulModWithReciprocal
		f1.mulModWithReciprocalWrapper(f2, f3, f4)
		if !checkEq(b1, f1) {
			t.Fatalf("Expected equality:\nf2= %x\nf3= %x\nf4= %x\n[ op ]==\nf = %x\nb = %x\n", f2, f3, f4, f1, b1)
		}

		// Test IMulMod
		f1.Set(f2)
		f1.IMulMod(f3, f4)
		if !checkEq(b1, f1) {
			t.Fatalf("IMulMod Expected equality:\nf2= %x\nf3= %x\nf4= %x\n[ op ]==\nf = %x\nb = %x\n", f2, f3, f4, f1, b1)
		}

		// Test IMulModWithReciprocal
		f1.Set(f2)
		f1.iMulModWithReciprocalWrapper(f3, f4)
		if !checkEq(b1, f1) {
			t.Fatalf("IMulModWithReciprocal Expected equality:\nf2= %x\nf3= %x\nf4= %x\n[ op ]==\nf = %x\nb = %x\n", f2, f3, f4, f1, b1)
		}

	}

	// Tests related to powers of 2
	// Power of 2 tests with all 6 permutations of operands for both functions

	f_minusone := &Int{^uint64(0), ^uint64(0), ^uint64(0), ^uint64(0)}

	b_one := big.NewInt(1)
	b_minusone := big.NewInt(0)
	b_minusone = b_minusone.Sub(b_minusone, b_one)

	for i := uint(0); i < 256; i++ {
		b := big.NewInt(0)
		f := NewInt(0)

		t1, t2, t3 := b, b, b
		u1, u2, u3 := f, f, f

		b1 := b.Lsh(b, i)
		f1 := f.Lsh(f, i)

		b2, f2 := randNums()
		for b2.Cmp(big.NewInt(0)) == 0 {
			b2, f2 = randNums()
		}

		b3, f3 := randNums()
		for b3.Cmp(big.NewInt(0)) == 0 {
			b3, f3 = randNums()
		}

		// Tests with one operand a power of 2

		// --- 1 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t1, t2, t3, b, u1, u2, u3, f, "f1", "f2", "f3")

		// --- 2 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t1, t3, t2, b, u1, u3, u2, f, "f1", "f3", "f2")

		// --- 3 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t2, t1, t3, b, u2, u1, u3, f, "f2", "f1", "f3")

		// --- 4 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t2, t3, t1, b, u2, u3, u1, f, "f2", "f3", "f1")

		// --- 5 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t3, t1, t2, b, u3, u1, u2, f, "f3", "f1", "f2")

		// --- 6 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t3, t2, t1, b, u3, u2, u1, f, "f3", "f2", "f1")

		// Tests with one operand 2^256 minus a power of 2

		f1.Xor(f1, f_minusone)
		b1.Xor(b1, b_minusone)

		// Tests with one operand a power of 2 plus 1

		b1.Add(b1, b_one)
		f1.AddUint64(f1, 1)

		// --- 1 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t1, t2, t3, b, u1, u2, u3, f, "f1", "f2", "f3")

		// --- 2 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t1, t3, t2, b, u1, u3, u2, f, "f1", "f3", "f2")

		// --- 3 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t2, t1, t3, b, u2, u1, u3, f, "f2", "f1", "f3")

		// --- 4 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t2, t3, t1, b, u2, u3, u1, f, "f2", "f3", "f1")

		// --- 5 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t3, t1, t2, b, u3, u1, u2, f, "f3", "f1", "f2")

		// --- 6 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t3, t2, t1, b, u3, u2, u1, f, "f3", "f2", "f1")

		f1.Xor(f1, f_minusone)
		b1.Xor(b1, b_minusone)

		// Tests with one operand a power of 2 plus 1

		b1.Add(b1, b_one)
		f1.AddUint64(f1, 1)

		// --- 1 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t1, t2, t3, b, u1, u2, u3, f, "f1", "f2", "f3")

		// --- 2 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t1, t3, t2, b, u1, u3, u2, f, "f1", "f3", "f2")

		// --- 3 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t2, t1, t3, b, u2, u1, u3, f, "f2", "f1", "f3")

		// --- 4 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t2, t3, t1, b, u2, u3, u1, f, "f2", "f3", "f1")

		// --- 5 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t3, t1, t2, b, u3, u1, u2, f, "f3", "f1", "f2")

		// --- 6 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t3, t2, t1, b, u3, u2, u1, f, "f3", "f2", "f1")

		// Tests with one operand a power of 2 minus 1

		if i == 0 {
			continue // skip zero operand
		}

		b1.Sub(b1, b_one)
		b1.Sub(b1, b_one)
		f1.SubUint64(f1, 2)

		// --- 1 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t1, t2, t3, b, u1, u2, u3, f, "f1", "f2", "f3")

		// --- 2 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t1, t3, t2, b, u1, u3, u2, f, "f1", "f3", "f2")

		// --- 3 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t2, t1, t3, b, u2, u1, u3, f, "f2", "f1", "f3")

		// --- 4 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t2, t3, t1, b, u2, u3, u1, f, "f2", "f3", "f1")

		// --- 5 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t3, t1, t2, b, u3, u1, u2, f, "f3", "f1", "f2")

		// --- 6 ---
		set3Big(b1, b2, b3, t1, t2, t3)
		set3Int(f1, f2, f3, u1, u2, u3)
		runMulModCase(t, t3, t2, t1, b, u3, u2, u1, f, "f3", "f2", "f1")
	}
}

func TestRandomMulDivOverflow(t *testing.T) {
	for i := 0; i < 10000; i++ {
		b1, f1 := randNums()
		b2, f2 := randNums()
		b3, f3 := randNums()

		f1a, f2a, f3a := f1.Clone(), f2.Clone(), f3.Clone()

		_, overflow := f1.MulDivOverflow(f1, f2, f3)
		if b3.BitLen() == 0 {
			b1.SetInt64(0)
		} else {
			b1.Div(b1.Mul(b1, b2), b3)
		}

		if err := checkOverflow(b1, f1, overflow); err != nil {
			t.Fatal(err)
		}
		if eq := checkEq(b1, f1); !eq {
			t.Fatalf("Expected equality:\nf1= %x\nf2= %x\nf3= %x\n[ - ]==\nf= %x\nb= %x\n", f1a, f2a, f3a, f1, b1)
		}
	}
}

func TestRandomMulDivOverflowRem(t *testing.T) {
	for i := 0; i < 10000; i++ {
		b1, f1 := randNums()
		b2, f2 := randNums()
		b3, f3 := randNums()

		f1a, f2a, f3a := f1.Clone(), f2.Clone(), f3.Clone()

		rem := new(Int)
		_, _, overflow := f1.MulDivOverflowRem(f1, f2, f3, rem)
		if b3.BitLen() == 0 {
			b1.SetInt64(0)
		} else {
			b1.Div(b1.Mul(b1, b2), b3)
		}

		if err := checkOverflow(b1, f1, overflow); err != nil {
			t.Fatal(err)
		}
		if eq := checkEq(b1, f1); !eq {
			t.Fatalf("Expected equality:\nf1= %x\nf2= %x\nf3= %x\n[ - ]==\nf= %x\nb= %x\n", f1a, f2a, f3a, f1, b1)
		}
		expRem := new(Int).MulMod(f1a, f2a, f3a)
		if !rem.Eq(expRem) {
			t.Fatalf("Expected remainder: %x, got %x", expRem, rem)
		}
	}
}

func TestMulDivOverflowRemAliasing(t *testing.T) {
	cases := append([][3]string{
		// A two-word d: the upper words of the remainder must be cleared.
		{"0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", "0x2", "0x10000000000000001"},
	}, ternTestCases...)
	for _, inputs := range cases {
		x, y, d := MustFromHex(inputs[0]), MustFromHex(inputs[1]), MustFromHex(inputs[2])
		wantQ, wantOverflow := new(Int).MulDivOverflow(x, y, d)
		wantR := new(Int).MulMod(x, y, d)
		for i, alias := range []func(x, y, d *Int) (z, m *Int){
			func(x, _, _ *Int) (*Int, *Int) { return x, new(Int) },
			func(_, y, _ *Int) (*Int, *Int) { return y, new(Int) },
			func(_, _, d *Int) (*Int, *Int) { return d, new(Int) },
			func(x, _, _ *Int) (*Int, *Int) { return new(Int), x },
			func(_, y, _ *Int) (*Int, *Int) { return new(Int), y },
			func(_, _, d *Int) (*Int, *Int) { return new(Int), d },
			func(_, _, _ *Int) (*Int, *Int) { z := new(Int); return z, z },
		} {
			x, y, d := x.Clone(), y.Clone(), d.Clone()
			z, m := alias(x, y, d)
			q, r, overflow := z.MulDivOverflowRem(x, y, d, m)
			if q != z || (z != m && r != m) {
				t.Fatalf("case %d: unexpected pointers returned", i)
			}
			if !q.Eq(wantQ) || !r.Eq(wantR) || overflow != wantOverflow {
				t.Fatalf("case %d: MulDivOverflowRem(%v)\nwant q=%#x r=%#x overflow=%v\nhave q=%#x r=%#x overflow=%v",
					i, inputs, wantQ, wantR, wantOverflow, q, r, overflow)
			}
		}
	}
}

func TestMulDivOverflowSemantics(t *testing.T) {
	two255 := new(Int).Lsh(NewInt(1), 255)
	for i, tc := range []struct {
		x, y, d     *Int
		q, r        *Int
		overflow    bool
		description string
	}{
		{two255, NewInt(2), NewInt(2), two255, new(Int), false, "product 2^256 overflows, quotient fits"},
		{two255, NewInt(3), NewInt(2), new(Int).Add(two255, new(Int).Rsh(two255, 1)), new(Int), false, "product > 2^256, quotient fits"},
		{two255, NewInt(2), NewInt(1), new(Int), new(Int), true, "quotient 2^256 is reported and wrapped"},
		{two255, NewInt(5), NewInt(2), new(Int).Rsh(two255, 1), new(Int), true, "quotient 5*2^254 wraps to 2^254"},
		{new(Int).Lsh(NewInt(1), 160), new(Int).Lsh(NewInt(1), 160), NewInt(1), new(Int), new(Int), true, "quotient 2^320"},
		{new(Int).Lsh(NewInt(1), 192), new(Int).Lsh(NewInt(1), 192), NewInt(1), new(Int), new(Int), true, "quotient 2^384"},
		{new(Int).Lsh(NewInt(1), 224), new(Int).Lsh(NewInt(1), 224), NewInt(1), new(Int), new(Int), true, "quotient 2^448"},
		{NewInt(10), NewInt(7), NewInt(4), NewInt(17), NewInt(2), false, "small values"},
		{NewInt(10), NewInt(7), NewInt(0), new(Int), new(Int), false, "zero divisor"},
		{new(Int).SetAllOne(), new(Int).SetAllOne(), NewInt(0), new(Int), new(Int), false, "zero divisor, large product"},
	} {
		q, overflow := new(Int).MulDivOverflow(tc.x, tc.y, tc.d)
		if !q.Eq(tc.q) || overflow != tc.overflow {
			t.Errorf("case %d (%s): MulDivOverflow: have q=%#x overflow=%v, want q=%#x overflow=%v",
				i, tc.description, q, overflow, tc.q, tc.overflow)
		}
		m := NewInt(42)
		q, r, overflow := NewInt(42).MulDivOverflowRem(tc.x, tc.y, tc.d, m)
		if !q.Eq(tc.q) || !r.Eq(tc.r) || overflow != tc.overflow {
			t.Errorf("case %d (%s): MulDivOverflowRem: have q=%#x r=%#x overflow=%v, want q=%#x r=%#x overflow=%v",
				i, tc.description, q, r, overflow, tc.q, tc.r, tc.overflow)
		}
	}
}

func TestRandomAbs(t *testing.T) {
	for i := 0; i < 10000; i++ {
		b, f1 := randHighNums()
		b2 := bigS256(big.NewInt(0).Set(b))
		b2.Abs(b2)
		f1a := new(Int).Abs(f1)

		if eq := checkEq(b2, f1a); !eq {
			bf, _ := FromBig(b2)
			t.Fatalf("Expected equality:\nf1= %x\n[ abs ]==\nf = %x\nbf= %x\nb = %x\n", f1, f1a, bf, b2)
		}
	}
}

func Test10KRandomSDiv(t *testing.T) { test10KRandom(t, "SDiv") }
func Test10KRandomLsh(t *testing.T)  { test10KRandom(t, "Lsh") }
func Test10KRandomRsh(t *testing.T)  { test10KRandom(t, "Rsh") }
func Test10KRandomSRsh(t *testing.T) { test10KRandom(t, "SRsh") }
func Test10KRandomExp(t *testing.T)  { test10KRandom(t, "Exp") }

func test10KRandom(t *testing.T, name string) {
	tc := lookupBinary(name)
	for i := 0; i < 10000; i++ {
		f1 := randNum()
		f2 := randNum()
		checkBinaryOperation(t, tc.name, tc.u256Fn, tc.bigFn, *f1, *f2)
	}
}

func TestSRsh(t *testing.T) {
	type testCase struct {
		arg string
		n   uint64
	}
	testCases := []testCase{
		{"0xFFFFEEEEDDDDCCCCBBBBAAAA9999888877776666555544443333222211110000", 0},
		{"0xFFFFEEEEDDDDCCCCBBBBAAAA9999888877776666555544443333222211110000", 16},
		{"0xFFFFEEEEDDDDCCCCBBBBAAAA9999888877776666555544443333222211110000", 64},
		{"0xFFFFEEEEDDDDCCCCBBBBAAAA9999888877776666555544443333222211110000", 96},
		{"0xFFFFEEEEDDDDCCCCBBBBAAAA9999888877776666555544443333222211110000", 127},
		{"0xFFFFEEEEDDDDCCCCBBBBAAAA9999888877776666555544443333222211110000", 128},
		{"0xFFFFEEEEDDDDCCCCBBBBAAAA9999888877776666555544443333222211110000", 129},
		{"0xFFFFEEEEDDDDCCCCBBBBAAAA9999888877776666555544443333222211110000", 192},
		{"0x8000000000000000000000000000000000000000000000000000000000000000", 254},
		{"0x8000000000000000000000000000000000000000000000000000000000000000", 255},
		{"0xFFFFEEEEDDDDCCCCBBBBAAAA9999888877776666555544443333222211110000", 256},
		{"0xFFFFEEEEDDDDCCCCBBBBAAAA9999888877776666555544443333222211110000", 300},
		{"0x7FFFEEEEDDDDCCCCBBBBAAAA9999888877776666555544443333222211110000", 16},
		{"0x7FFFEEEEDDDDCCCCBBBBAAAA9999888877776666555544443333222211110000", 256},
	}
	op := lookupBinary("SRsh")
	for _, tc := range testCases {
		arg := MustFromHex(tc.arg)
		n := NewInt(tc.n)
		checkBinaryOperation(t, op.name, op.u256Fn, op.bigFn, *arg, *n)
	}
}

func TestByte(t *testing.T) {
	input, err := FromHex("0x102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f")
	if err != nil {
		t.Fatal(err)
	}
	for i := uint64(0); i < 35; i++ {
		var (
			z     = input.Clone()
			index = NewInt(i)
			have  = z.Byte(index)
			want  = NewInt(i)
		)
		if i >= 32 {
			want.Clear()
		}
		if !have.Eq(want) {
			t.Fatalf("index %d: have %#x want %#x", i, have, want)
		}
		// Also check that we indeed modified the z
		if z != have {
			t.Fatalf("index %d: should return self %v %v", i, z, have)
		}
	}
}

func TestSignExtend(t *testing.T) {
	type testCase struct {
		arg string
		n   uint64
	}
	testCases := []testCase{
		{"10000000000000000", 2},
		{"8080808080808080808080808080808080808080808080808080808080808080", 0},
		{"8080808080808080808080808080808080808080808080808080808080808080", 1},
		{"8080808080808080808080808080808080808080808080808080808080808080", 2},
		{"8080808080808080808080808080808080808080808080808080808080808080", 3},
		{"8080808080808080808080808080808080808080808080808080808080808080", 8},
		{"8080808080808080808080808080808080808080808080808080808080808080", 18},
		{"8080808080808080808080808080808080808080808080808080808080808080", 30},
		{"8080808080808080808080808080808080808080808080808080808080808080", 31},
		{"8080808080808080808080808080808080808080808080808080808080808080", 32},
		{"4040404040404040404040404040404040404040404040404040404040404040", 0},
		{"4040404040404040404040404040404040404040404040404040404040404040", 1},
		{"4040404040404040404040404040404040404040404040404040404040404040", 15},
		{"4040404040404040404040404040404040404040404040404040404040404040", 19},
		{"4040404040404040404040404040404040404040404040404040404040404040", 30},
		{"4040404040404040404040404040404040404040404040404040404040404040", 31},
		{"4040404040404040404040404040404040404040404040404040404040404040", 32},
	}
	op := lookupBinary("ExtendSign")
	for _, tc := range testCases {
		arg := new(Int).SetBytes(hex2Bytes(tc.arg))
		n := new(Int).SetUint64(tc.n)
		checkBinaryOperation(t, op.name, op.u256Fn, op.bigFn, *arg, *n)
	}
}

func TestAddSubUint64(t *testing.T) {
	type testCase struct {
		arg string
		n   uint64
	}
	testCases := []testCase{
		{"0", 1},
		{"1", 0},
		{"1", 1},
		{"1", 3},
		{"0x10000000000000000", 1},
		{"0x100000000000000000000000000000000", 1},
		{"0", 0xffffffffffffffff},
		{"1", 0xffffffff},
		{"0xffffffffffffffff", 1},
		{"0xffffffffffffffff", 0xffffffffffffffff},
		{"0x10000000000000000", 1},
		{"0xfffffffffffffffffffffffffffffffff", 1},
		{"0xfffffffffffffffffffffffffffffffff", 2},
	}

	for i := 0; i < len(testCases); i++ {
		tc := &testCases[i]
		bigArg, _ := new(big.Int).SetString(tc.arg, 0)
		arg, _ := FromBig(bigArg)
		{ // SubUint64
			want, _ := FromBig(bigU256(new(big.Int).Sub(bigArg, new(big.Int).SetUint64(tc.n))))
			have := new(Int).SetAllOne().SubUint64(arg, tc.n)
			if !have.Eq(want) {
				t.Logf("args: %s, %d\n", tc.arg, tc.n)
				t.Logf("want : %x\n", want)
				t.Logf("have : %x\n\n", have)
				t.Fail()
			}
		}
		{ // ISubUint64 (in-place version)
			want, _ := FromBig(bigU256(new(big.Int).Sub(bigArg, new(big.Int).SetUint64(tc.n))))
			have := new(Int).Set(arg)
			have.ISubUint64(tc.n)
			if !have.Eq(want) {
				t.Logf("ISubUint64 args: %s, %d\n", tc.arg, tc.n)
				t.Logf("want : %x\n", want)
				t.Logf("have : %x\n\n", have)
				t.Fail()
			}
		}
		{ // ISub (in-place version)
			want, _ := FromBig(bigU256(new(big.Int).Sub(bigArg, new(big.Int).SetUint64(tc.n))))
			have := new(Int).Set(arg)
			have.ISub(NewInt(tc.n))
			if !have.Eq(want) {
				t.Logf("ISub args: %s, %d\n", tc.arg, tc.n)
				t.Logf("want : %x\n", want)
				t.Logf("have : %x\n\n", have)
				t.Fail()
			}
		}
		{ // AddUint64
			want, _ := FromBig(bigU256(new(big.Int).Add(bigArg, new(big.Int).SetUint64(tc.n))))
			have := new(Int).AddUint64(arg, tc.n)
			if !have.Eq(want) {
				t.Logf("args: %s, %d\n", tc.arg, tc.n)
				t.Logf("want : %x\n", want)
				t.Logf("have : %x\n\n", have)
				t.Fail()
			}
		}
		{ // IAddUint64 (in-place version)
			want, _ := FromBig(bigU256(new(big.Int).Add(bigArg, new(big.Int).SetUint64(tc.n))))
			have := new(Int).Set(arg)
			have.IAddUint64(tc.n)
			if !have.Eq(want) {
				t.Logf("IAddUint64 args: %s, %d\n", tc.arg, tc.n)
				t.Logf("want : %x\n", want)
				t.Logf("have : %x\n\n", have)
				t.Fail()
			}
		}
		{ // IAdd (in-place version)
			want, _ := FromBig(bigU256(new(big.Int).Add(bigArg, new(big.Int).SetUint64(tc.n))))
			have := new(Int).Set(arg)
			have.IAdd(NewInt(tc.n))
			if !have.Eq(want) {
				t.Logf("Iadd args: %s, %d\n", tc.arg, tc.n)
				t.Logf("want : %x\n", want)
				t.Logf("have : %x\n\n", have)
				t.Fail()
			}
		}
	}
}

func TestSGT(t *testing.T) {

	x := new(Int).SetBytes(hex2Bytes("fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe"))
	y := new(Int).SetBytes(hex2Bytes("00"))
	actual := x.Sgt(y)
	if actual {
		t.Fatalf("Expected %v false", actual)
	}

	x = new(Int).SetBytes(hex2Bytes("00"))
	y = new(Int).SetBytes(hex2Bytes("fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe"))
	actual = x.Sgt(y)
	if !actual {
		t.Fatalf("Expected %v true", actual)
	}
}

const (
	// number of bits in a big.Word
	wordBits = 32 << (uint64(^big.Word(0)) >> 63)
)

// TestFixedExpReusedArgs tests the cases in Exp() where the arguments (including result) alias the same objects.
func TestFixedExpReusedArgs(t *testing.T) {
	f2 := Int{2, 0, 0, 0}
	f2.Exp(&f2, &f2)
	requireEq(t, big.NewInt(2*2), &f2, "")

	// TODO: This is tested in TestBinOp().
	f3 := Int{3, 0, 0, 0}
	f4 := Int{4, 0, 0, 0}
	f3.Exp(&f4, &f3)
	requireEq(t, big.NewInt(4*4*4), &f3, "")

	// TODO: This is tested in TestBinOp().
	f5 := Int{5, 0, 0, 0}
	f6 := Int{6, 0, 0, 0}
	f6.Exp(&f6, &f5)
	requireEq(t, big.NewInt(6*6*6*6*6), &f6, "")

	f3 = Int{3, 0, 0, 0}
	fr := new(Int).Exp(&f3, &f3)
	requireEq(t, big.NewInt(3*3*3), fr, "")
}

func TestPaddingRepresentation(t *testing.T) {
	a := big.NewInt(0xFF0AFcafe)
	aa := new(Int).SetUint64(0xFF0afcafe)
	bb := new(Int).SetBytes(a.Bytes())
	if !aa.Eq(bb) {
		t.Fatal("aa != bb")
	}

	check := func(padded []byte, expectedHex string) {
		if expected := hex2Bytes(expectedHex); !bytes.Equal(padded, expected) {
			t.Errorf("incorrect padded bytes: %x, expected: %x", padded, expected)
		}
	}

	check(aa.PaddedBytes(32), "0000000000000000000000000000000000000000000000000000000ff0afcafe")
	check(aa.PaddedBytes(20), "0000000000000000000000000000000ff0afcafe")
	check(aa.PaddedBytes(40), "00000000000000000000000000000000000000000000000000000000000000000000000ff0afcafe")

	bytearr := hex2Bytes("0e320219838e859b2f9f18b72e3d4073ca50b37d")
	a = new(big.Int).SetBytes(bytearr)
	aa = new(Int).SetBytes(bytearr)
	bb = new(Int).SetBytes(a.Bytes())
	if !aa.Eq(bb) {
		t.Fatal("aa != bb")
	}

	check(aa.PaddedBytes(0), "")
	check(aa.PaddedBytes(1), "7d")
	check(aa.PaddedBytes(7), "3d4073ca50b37d")
	check(aa.PaddedBytes(8), "2e3d4073ca50b37d")
	check(aa.PaddedBytes(9), "b72e3d4073ca50b37d")
	check(aa.PaddedBytes(32), "0000000000000000000000000e320219838e859b2f9f18b72e3d4073ca50b37d")
	check(aa.PaddedBytes(20), "0e320219838e859b2f9f18b72e3d4073ca50b37d")
	check(aa.PaddedBytes(40), "00000000000000000000000000000000000000000e320219838e859b2f9f18b72e3d4073ca50b37d")
}

func TestWriteToSlice(t *testing.T) {
	x1 := hex2Bytes("fe7fb0d1f59dfe9492ffbf73683fd1e870eec79504c60144cc7f5fc2bad1e611")
	a := big.NewInt(0).SetBytes(x1)

	// Test filling slices that are smaller and smaller
	for length := 32; length > 0; length-- {
		fa, _ := FromBig(a)
		dest := make([]byte, length)
		fa.WriteToSlice(dest)
		if !bytes.Equal(dest, x1[32-length:]) {
			t.Errorf("got %x, expected %x", dest, x1)
		}
	}
	// Test filling a too-large buffer already filled with data
	// Should fill the leftmost 32 bytes, not touch the other things
	{
		dest := hex2Bytes("ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff")
		exp := hex2Bytes("fe7fb0d1f59dfe9492ffbf73683fd1e870eec79504c60144cc7f5fc2bad1e611ffffffffffffffff")
		fa, _ := FromBig(a)
		fa.WriteToSlice(dest)
		if !bytes.Equal(dest, exp) {
			t.Errorf("got %x, expected %x", dest, x1)
		}
	}
	// Test an empty slice, no panics please
	{
		var dest []byte
		var exp []byte
		fa, _ := FromBig(a)
		fa.WriteToSlice(dest)
		if !bytes.Equal(dest, exp) {
			t.Errorf("got %x, expected %x", dest, x1)
		}
	}
}

func TestInt_WriteToArray(t *testing.T) {
	x1 := hex2Bytes("0102030405060708090a0b0c0d0ed1e870eec79504c60144cc7f5fc2bad1e611")
	a := big.NewInt(0).SetBytes(x1)
	fa, _ := FromBig(a)

	{
		dest := [20]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
		fa.WriteToArray20(&dest)
		exp := hex2Bytes("0d0ed1e870eec79504c60144cc7f5fc2bad1e611")
		if !bytes.Equal(dest[:], exp) {
			t.Errorf("got %x, expected %x", dest, exp)
		}
	}
	{
		dest := [32]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
		fa.WriteToArray32(&dest)
		exp := hex2Bytes("0102030405060708090a0b0c0d0ed1e870eec79504c60144cc7f5fc2bad1e611")
		if !bytes.Equal(dest[:], exp) {
			t.Errorf("got %x, expected %x", dest, exp)
		}
	}
	{ // A 36-byte slice: the first 32 bytes are overwritten
		dest := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
			0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
		fa.PutUint256(dest)
		exp := hex2Bytes("0102030405060708090a0b0c0d0ed1e870eec79504c60144cc7f5fc2bad1e611ffffffff")
		if !bytes.Equal(dest[:], exp) {
			t.Errorf("got %x, expected %x", dest, exp)
		}
	}
}

type gethAddress [20]byte

// SetBytes sets the address to the value of b.
// If b is larger than len(a) it will panic.
func (a *gethAddress) setBytes(b []byte) {
	if len(b) > len(a) {
		b = b[len(b)-20:]
	}
	copy(a[20-len(b):], b)
}

// BytesToAddress returns Address with value b.
// If b is larger than len(h), b will be cropped from the left.
func bytesToAddress(b []byte) gethAddress {
	var a gethAddress
	a.setBytes(b)
	return a
}

type gethHash [32]byte

// SetBytes sets the address to the value of b.
// If b is larger than len(a) it will panic.
func (a *gethHash) setBytes(b []byte) {
	if len(b) > len(a) {
		b = b[len(b)-32:]
	}
	copy(a[32-len(b):], b)
}

// BytesToHash returns gethHash with value b.
// If b is larger than len(h), b will be cropped from the left.
func bytesToHash(b []byte) gethHash {
	var a gethHash
	a.setBytes(b)
	return a
}

func TestByteRepresentation(t *testing.T) {
	for i, tt := range []string{
		"1337fafafa0e320219838e859b2f9f18b72e3d4073ca50b37d",
		"fafafa0e320219838e859b2f9f18b72e3d4073ca50b37d",
		"0e320219838e859b2f9f18b72e3d4073ca50b37d",
		"320219838e859b2f9f18b72e3d4073ca50b37d",
		"838e859b2f9f18b72e3d4073ca50b37d",
		"38e859b2f9f18b72e3d4073ca50b37d",
		"f18b72e3d4073ca50b37d",
		"b37d",
		"01",
		"",
		"00",
	} {
		bytearr := hex2Bytes(tt)
		// big.Int -> address, hash
		a := big.NewInt(0).SetBytes(bytearr)
		want20 := bytesToAddress(a.Bytes())
		want32 := bytesToHash(a.Bytes())

		// uint256.Int -> address
		b := new(Int).SetBytes(bytearr)
		have20 := gethAddress(b.Bytes20())
		have32 := gethHash(b.Bytes32())

		if have, want := want20, have20; have != want {
			t.Errorf("test %d: have %x want %x", i, have, want)
		}
		if have, want := want32, have32; have != want {
			t.Errorf("test %d: have %x want %x", i, have, want)
		}
	}
}

func testLog10(t *testing.T, z *Int) {
	want := uint(len(z.Dec()))
	if want > 0 {
		want--
	}
	if have := z.Log10(); have != want {
		t.Errorf("%s (%s): have %v want %v", z.Hex(), z.Dec(), have, want)
	}
}

func TestLog10(t *testing.T) {
	testLog10(t, new(Int))
	for i := uint(0); i < 255; i++ {
		z := NewInt(1)
		testLog10(t, z.Lsh(z, i))
		if i != 0 {
			testLog10(t, new(Int).SubUint64(z, 1))
		}
	}
	z := NewInt(1)
	ten := NewInt(10)
	for i := uint(0); i < 80; i++ {
		testLog10(t, z.Mul(z, ten))
		testLog10(t, new(Int).SubUint64(z, 1))
	}
}

func FuzzLog10(f *testing.F) {
	f.Fuzz(func(t *testing.T, aa, bb, cc, dd uint64) {
		testLog10(t, &Int{aa, bb, cc, dd})
	})
}

func BenchmarkLog10(b *testing.B) {
	var u256Ints []*Int
	var bigints []*big.Int

	for i := uint(0); i < 255; i++ {
		a := NewInt(1)
		a.Lsh(a, i)
		u256Ints = append(u256Ints, a)
		bigints = append(bigints, a.ToBig())
	}
	b.Run("Log10/uint256", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			for _, z := range u256Ints {
				_ = z.Log10()
			}
		}
	})
	b.Run("Log10/big", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			for _, z := range bigints {
				f, _ := new(big.Float).SetInt(z).Float64()
				_ = int(math.Log10(f))
			}
		}
	})
}

func TestCmpUint64(t *testing.T) {
	check := func(z *Int, x uint64) {
		want := z.ToBig().Cmp(new(big.Int).SetUint64(x))
		have := z.CmpUint64(x)
		if have != want {
			t.Errorf("%s.CmpUint64( %x ) : have %v want %v", z.Hex(), x, have, want)
		}
	}
	for i := uint(0); i < 255; i++ {
		z := NewInt(1)
		z.Lsh(z, i)
		check(z, new(Int).Set(z).Uint64())                               // z, z
		check(z, new(Int).AddUint64(z, 1).Uint64())                      // z, z + 1
		check(z, new(Int).SubUint64(z, 1).Uint64())                      // z, z - 1
		check(z, new(big.Int).Rsh(new(Int).Set(z).ToBig(), 64).Uint64()) // z, z >> 64
	}
}

func TestCmpBig(t *testing.T) {
	check := func(z *Int, x *big.Int) {
		want := z.ToBig().Cmp(x)
		have := z.CmpBig(x)
		if have != want {
			t.Errorf("%s.CmpBig( %x ) : have %v want %v", z.Hex(), x, have, want)
		}
	}
	for i := uint(0); i < 255; i++ {
		z := NewInt(1)
		z.Lsh(z, i)
		check(z, new(Int).Set(z).ToBig())                        // z, z
		check(z, new(Int).AddUint64(z, 1).ToBig())               // z, z + 1
		check(z, new(Int).SubUint64(z, 1).ToBig())               // z, z - 1
		check(z, new(big.Int).Neg(new(Int).Set(z).ToBig()))      // z, -z
		check(z, new(big.Int).Lsh(new(Int).Set(z).ToBig(), 256)) // z, z << 256
	}
}

// TestExpClosedForms checks the shapes that Exp answers without the square-and-multiply loop, and the
// ones next to them, against big.Int, with z aliasing either argument.
func TestExpClosedForms(t *testing.T) {
	one := NewInt(1)
	var bases []*Int
	for _, k := range []uint{0, 1, 2, 7, 63, 64, 65, 127, 128, 200, 255} {
		p := new(Int).Lsh(one, k)
		bases = append(bases, p, new(Int).Mul(p, NewInt(3)), new(Int).AddUint64(p, 1), new(Int).SubUint64(p, 1))
	}
	bases = append(bases, new(Int), new(Int).SetAllOne(), new(Int).SubUint64(new(Int).SetAllOne(), 1),
		NewInt(10), NewInt(256), NewInt(0xffffffff), NewInt(1<<32), MustFromHex("0xabcdef090807060504030201ffffffffffffffffffffffffffffffffffffffff"))
	var exps []*Int
	for _, e := range []uint64{0, 1, 2, 3, 4, 7, 8, 18, 19, 20, 31, 32, 33, 40, 41, 63, 64, 65, 255, 256, 257, 1<<62 - 1, 1 << 62, 1<<62 + 1, 1<<63 + 5, ^uint64(0)} {
		exps = append(exps, NewInt(e))
	}
	exps = append(exps, &Int{0, 1}, &Int{5, 1}, &Int{^uint64(0), ^uint64(0)}, &Int{3, 0, 7}, &Int{1, 2, 3, 4}, new(Int).SetAllOne(), new(Int).Lsh(one, 255))
	for _, b := range bases {
		for _, e := range exps {
			want, _ := FromBig(new(big.Int).Exp(b.ToBig(), e.ToBig(), bigtt256))
			if got := new(Int).Exp(b, e); !got.Eq(want) {
				t.Fatalf("Exp(%#x, %#x) = %#x, want %#x", b, e, got, want)
			}
			if got := b.Clone(); !got.Exp(got, e).Eq(want) {
				t.Fatalf("Exp(%#x, %#x) with z = base = %#x, want %#x", b, e, got, want)
			}
			if got := e.Clone(); !got.Exp(b, got).Eq(want) {
				t.Fatalf("Exp(%#x, %#x) with z = exponent = %#x, want %#x", b, e, got, want)
			}
		}
	}
}
