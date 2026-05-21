//go:build amd64 && !nosasm

package broadword

import (
	"golang.org/x/sys/cpu"
)

var hasBMI2 = cpu.X86.HasBMI2

// select64BMI2 is implemented in bmi2_amd64.s
func select64BMI2(word uint64, j uint64) uint64
