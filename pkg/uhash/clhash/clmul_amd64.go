//go:build amd64 && !nosasm

package clhash

// clmul is implemented in clmul_amd64.s
func clmul(a, b uint64) (lo, hi uint64)
