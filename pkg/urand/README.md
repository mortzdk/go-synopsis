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
| **Xorshift** | **~3.1 ns** | ~4.3 ns |
| **MWC** | ~3.2 ns | **~3.4 ns** |
| **GoRand** | ~7.8 ns | ~8.2 ns |
| **Hardware** | ~2200 ns | ~2200 ns |

## Concurrency

No implementation in this package (`mwc`, `xorshift`, `gorand`, `rdrand`) is safe for
concurrent use: `Uint64`/`Float64` advance mutable internal state with plain,
unsynchronized reads and writes. Callers that need concurrent draws must give each
goroutine its own `Source` rather than share one.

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
