//go:build !amd64 || nosasm

package broadword

var hasBMI2 = false

func select64BMI2(word uint64, j uint64) uint64 {
	// Should not be called if hasBMI2 is false, but provided for safety.
	return 64
}
