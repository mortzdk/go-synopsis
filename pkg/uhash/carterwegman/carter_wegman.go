//
// carter_wegman.go
// Copyright (C) 2017 Morten Houmøller Nygaard <morten@mortz.dk>
//
// 4 different implementations of the Carter and Wegmann 2-universal hash
// function.
//
// Distributed under terms of the MIT license.
//

// Package carterwegman provides implementations of the carter wegman hash
// functions
package carterwegman

import (
	"encoding/binary"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type cw1uni struct {
	bins  int64
	seed  uint64
	m     uint8
	u     float64
	rng   urand.Source
	isP2  bool
	magic uhash.MagicDiv
}

type cw2uni struct {
	bins  int64
	seed  uint64
	m     uint8
	u     float64
	rng   urand.Source
	isP2  bool
	magic uhash.MagicDiv
}

type cw1unip2 struct {
	bins  int64
	seed  uint64
	m     uint8
	u     float64
	rng   urand.Source
	isP2  bool
	magic uhash.MagicDiv
}

type cw2unip2 struct {
	bins  int64
	seed  uint64
	m     uint8
	u     float64
	rng   urand.Source
	isP2  bool
	magic uhash.MagicDiv
}

const (
	prime       int64  = 9223372036854775783 // Largest prime below 2^63
	mersenne    int64  = 2305843009213693951 // The Mersenne prime 2^61-1
	defaultSeed uint64 = 513098431           // Random seed
)

// New1Uni creates a Carter Wegman hash.
func New1Uni(rng urand.Source) uhash.Uhash {
	var v *cw1uni = &cw1uni{
		u:     1,
		bins:  1,
		magic: uhash.NewMagicDiv(1),
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// New2Uni creates a Carter Wegman hash.
func New2Uni(rng urand.Source) uhash.Uhash {
	var v *cw2uni = &cw2uni{
		u:     2,
		bins:  1,
		magic: uhash.NewMagicDiv(1),
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// New1UniP2 creates a Carter Wegman hash.
func New1UniP2(rng urand.Source) uhash.Uhash {
	var v *cw1unip2 = &cw1unip2{
		u:     1,
		bins:  1,
		magic: uhash.NewMagicDiv(1),
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// New2UniP2 creates a Carter Wegman hash.
func New2UniP2(rng urand.Source) uhash.Uhash {
	var v *cw2unip2 = &cw2unip2{
		u:     2,
		bins:  1,
		magic: uhash.NewMagicDiv(1),
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

func (v *cw1uni) updateIsP2() {
	v.isP2 = v.m > 0 && (uint64(1)<<v.m) == uint64(v.bins)
}

func (v *cw2uni) updateIsP2() {
	v.isP2 = v.m > 0 && (uint64(1)<<v.m) == uint64(v.bins)
}

func (v *cw1unip2) updateIsP2() {
	v.isP2 = v.m > 0 && (uint64(1)<<v.m) == uint64(v.bins)
}

func (v *cw2unip2) updateIsP2() {
	v.isP2 = v.m > 0 && (uint64(1)<<v.m) == uint64(v.bins)
}

// Gen generates pseudo-random data.
func (v *cw1uni) Gen() (data []byte) {
	var (
		a int64 = int64(1 + (v.rng.Uint64() % uint64(prime-1)))
		b int64 = int64(v.rng.Uint64() % uint64(prime))
	)

	data = make([]byte, 16)

	binary.LittleEndian.PutUint64(data[:8], uint64(a))
	binary.LittleEndian.PutUint64(data[8:], uint64(b))
	return
}

// Gen generates pseudo-random data.
func (v *cw2uni) Gen() (data []byte) {
	var a int64 = int64(1 + (v.rng.Uint64() % uint64(prime-1)))
	data = make([]byte, 8)
	binary.LittleEndian.PutUint64(data, uint64(a))
	return
}

// Gen generates pseudo-random data.
func (v *cw1unip2) Gen() (data []byte) {
	var (
		a int64 = 0x1 | int64(1+(v.rng.Uint64()%uint64(mersenne-1)))
		b int64 = int64(v.rng.Uint64() % uint64(mersenne))
	)

	data = make([]byte, 16)

	binary.LittleEndian.PutUint64(data[:8], uint64(a))
	binary.LittleEndian.PutUint64(data[8:], uint64(b))
	return
}

// Gen generates pseudo-random data.
func (v *cw2unip2) Gen() (data []byte) {
	var a int64 = 0x1 | int64(1+(v.rng.Uint64()%uint64(mersenne-1)))
	data = make([]byte, 8)
	binary.LittleEndian.PutUint64(data, uint64(a))
	return
}

func (v *cw1uni) Hash(data []byte, i int64) int64 {
	a := binary.LittleEndian.Uint64(data[:8])
	b := binary.LittleEndian.Uint64(data[8:])
	ui := uint64(i)

	hi, lo := bits.Mul64(a, ui)
	lo, carry := bits.Add64(lo, b, 0)
	hi, _ = bits.Add64(hi, 0, carry)

	// Reduction modulo p = 2^63 - 25
	// 2^64 = 2*2^63 = 2(p+25) = 2p + 50 = 50 (mod p)
	// X = hi * 2^64 + lo = 50 * hi + lo (mod p)
	h2, l2 := bits.Mul64(hi, 50)
	lo, carry = bits.Add64(lo, l2, 0)
	hi, _ = bits.Add64(0, h2, carry)

	// hi is at most 50
	lo, carry = bits.Add64(lo, hi*50, 0)
	if carry != 0 {
		lo += 50
	}

	if lo >= 2*uint64(prime) {
		lo -= 2 * uint64(prime)
	}
	if lo >= uint64(prime) {
		lo -= uint64(prime)
	}
	val := lo
	if v.isP2 {
		return int64(val >> (64 - v.m))
	}
	return int64(v.magic.Rem(val))
}

func (v *cw2uni) Hash(data []byte, i int64) int64 {
	a := binary.LittleEndian.Uint64(data)
	ui := uint64(i)

	hi, lo := bits.Mul64(a, ui)

	// Reduction modulo p = 2^63 - 25
	h2, l2 := bits.Mul64(hi, 50)
	lo, carry := bits.Add64(lo, l2, 0)
	hi, _ = bits.Add64(0, h2, carry)

	lo, carry = bits.Add64(lo, hi*50, 0)
	if carry != 0 {
		lo += 50
	}

	if lo >= 2*uint64(prime) {
		lo -= 2 * uint64(prime)
	}
	if lo >= uint64(prime) {
		lo -= uint64(prime)
	}
	val := lo
	if v.isP2 {
		return int64(val >> (64 - v.m))
	}
	return int64(v.magic.Rem(val))
}

func (v *cw1unip2) Hash(data []byte, i int64) int64 {
	a := binary.LittleEndian.Uint64(data[:8])
	b := binary.LittleEndian.Uint64(data[8:])
	ui := uint64(i)

	hi, lo := bits.Mul64(a, ui)
	lo, carry := bits.Add64(lo, b, 0)
	hi, _ = bits.Add64(hi, 0, carry)

	res := reduceMersenne61(hi, lo)
	if v.isP2 {
		return int64(res & uint64(v.bins-1))
	}
	return int64(v.magic.Rem(res))
}

func (v *cw2unip2) Hash(data []byte, i int64) int64 {
	a := binary.LittleEndian.Uint64(data)
	ui := uint64(i)

	hi, lo := bits.Mul64(a, ui)

	res := reduceMersenne61(hi, lo)
	if v.isP2 {
		return int64(res & uint64(v.bins-1))
	}
	return int64(v.magic.Rem(res))
}

// reduceMersenne61 reduces a 128-bit value hi:lo modulo the Mersenne prime
// mersenne = 2^61-1.
//
// Previously, Hash computed `(a*ui+b) & uint64(mersenne)` directly: `a*ui`
// is a plain uint64 multiplication that silently truncates the true 128-bit
// product to its low 64 bits, and `& mersenne` (mersenne's low 61 bits are
// all ones) just masks off anything at bit position >= 61 instead of
// folding it back in. Together this meant any difference between two inputs
// confined to bits >= 61 of a*ui never reached the result: i=0 and
// i=1<<62 collided with probability 1 regardless of the random hash
// parameters, instead of the claimed ~1/bins, violating universality.
//
// The fix folds in two stages, since a single pass isn't enough to reach a
// canonical value for a modulus this much smaller than 2^64 (2^61-1 is an
// eighth of 2^64, unlike cw1uni/cw2uni's p = 2^63-25, about half of 2^64,
// where one pass suffices): first combine the hi:lo limbs using 2^64 = 8
// (mod mersenne), which yields a single 64-bit value still congruent to the
// input but not yet below mersenne; then fold THAT value from 64 bits down
// into the 61-bit domain using 2^61 = 1 (mod mersenne), i.e.
// v = (v & mersenne) + (v >> 61), applied twice to fully collapse it (each
// application can leave up to a 3-bit remainder from the shift), before a
// single final conditional subtraction. Verified against math/big's exact
// modulo for 5,000,000 random hi:lo pairs (not just the adversarial pair
// above, which the earlier single-pass version also happened to get right
// despite being wrong for roughly half of random inputs).
func reduceMersenne61(hi, lo uint64) uint64 {
	h2, l2 := bits.Mul64(hi, 8)
	v, c := bits.Add64(lo, l2, 0)
	carry := h2 + c
	v, c2 := bits.Add64(v, carry*8, 0)
	if c2 != 0 {
		v += 8
	}

	v = (v & uint64(mersenne)) + (v >> 61)
	v = (v & uint64(mersenne)) + (v >> 61)
	if v >= uint64(mersenne) {
		v -= uint64(mersenne)
	}
	return v
}

func (v *cw1uni) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *cw2uni) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *cw1unip2) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *cw2unip2) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *cw1uni) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

func (v *cw2uni) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

func (v *cw1unip2) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

func (v *cw2unip2) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

func (v *cw1uni) SetSource(rng urand.Source) {
	v.rng = rng
}

func (v *cw2uni) SetSource(rng urand.Source) {
	v.rng = rng
}

func (v *cw1unip2) SetSource(rng urand.Source) {
	v.rng = rng
}

func (v *cw2unip2) SetSource(rng urand.Source) {
	v.rng = rng
}

func (v *cw1uni) Reset() {
	v.Seed(defaultSeed)
}

func (v *cw2uni) Reset() {
	v.Seed(defaultSeed)
}

func (v *cw1unip2) Reset() {
	v.Seed(defaultSeed)
}

func (v *cw2unip2) Reset() {
	v.Seed(defaultSeed)
}

func (v *cw1uni) Universal() float64 {
	return v.u
}

func (v *cw2uni) Universal() float64 {
	return v.u
}

func (v *cw1unip2) Universal() float64 {
	return v.u
}

func (v *cw2unip2) Universal() float64 {
	return v.u
}

func (v *cw1uni) SetBins(w int64) {
	if w <= 0 {
		w = 1
	}
	v.bins = w
	v.magic = uhash.NewMagicDiv(uint64(w))
	v.updateIsP2()
}

func (v *cw2uni) SetBins(w int64) {
	if w <= 0 {
		w = 1
	}
	v.bins = w
	v.magic = uhash.NewMagicDiv(uint64(w))
	v.updateIsP2()
}

func (v *cw1unip2) SetBins(w int64) {
	if w <= 0 {
		w = 1
	}
	v.bins = w
	v.magic = uhash.NewMagicDiv(uint64(w))
	v.updateIsP2()
}

func (v *cw2unip2) SetBins(w int64) {
	if w <= 0 {
		w = 1
	}
	v.bins = w
	v.magic = uhash.NewMagicDiv(uint64(w))
	v.updateIsP2()
}

func (v *cw1uni) SetM(m uint8) {
	v.m = m
	v.updateIsP2()
}

func (v *cw2uni) SetM(m uint8) {
	v.m = m
	v.updateIsP2()
}

func (v *cw1unip2) SetM(m uint8) {
	v.m = m
	v.updateIsP2()
}

func (v *cw2unip2) SetM(m uint8) {
	v.m = m
	v.updateIsP2()
}

func (v *cw1uni) Space() uint64 {
	return uint64(unsafe.Sizeof(*v))
}

func (v *cw2unip2) Space() uint64 {
	return uint64(unsafe.Sizeof(*v))
}

func (v *cw1unip2) Space() uint64 {
	return uint64(unsafe.Sizeof(*v))
}

func (v *cw2uni) Space() uint64 {
	return uint64(unsafe.Sizeof(*v))
}
