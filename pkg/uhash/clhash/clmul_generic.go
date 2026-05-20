//go:build !amd64 || nosasm

package clhash

func clmul(a, b uint64) (lo, hi uint64) {
	var rLo, rHi uint64
	for i := 0; i < 64; i++ {
		if (b>>i)&1 != 0 {
			rLo ^= a << i
			if i > 0 {
				rHi ^= a >> (64 - i)
			}
		}
	}
	return rLo, rHi
}
