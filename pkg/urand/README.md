# urand

`urand` provides high-performance random number generators (RNG) and common interfaces for the Synopsis library. These generators are optimized for throughput and minimal latency, suitable for high-frequency sampling and hashing operations.

## Implementations

| Generator | Package | Notes |
| :--- | :--- | :--- |
| **Xorshift** | `xorshift` | **Fastest bitwise.** 64-bit state, extremely low latency. |
| **MWC** | `mwc` | Multiply-with-Carry. Fast float generation. |
| **Hardware** | `rdrand` | **True hardware randomness.** Leverages Intel RDRAND instruction. |
| **GoRand** | `gorand` | Wrapper for `math/rand.Rand`. |

## Benchmarks (latency per op)

| Generator | `Uint64` | `Float64` |
| :--- | :--- | :--- |
| **Xorshift** | **~3.0 ns** | ~8.0 ns |
| **MWC** | ~5.3 ns | **~3.1 ns** |
| **GoRand** | ~6.2 ns | ~5.7 ns |
| **Hardware** | ~2200 ns | ~2200 ns |

## RNG Utilities

The package also provides generic high-performance utilities for common random operations:

- **`Intn(src Source, n int) int`**: Generates a random integer in $[0, n)$ using the fast "high-bits of product" method.
- **`Shuffle[T any](src Source, values []T)`**: Generic in-place Fisher-Yates shuffle.

## Usage

```go
import (
    "github.com/mortzdk/go-synopsis/pkg/urand"
    "github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

// Create a new Xorshift source
src := xorshift.New(42)

// Shuffle a slice
data := []int{1, 2, 3, 4, 5}
urand.Shuffle(src, data)

// Get random range
val := urand.Intn(src, 100) // [0, 10)
```
