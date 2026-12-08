# urand

`urand` provides high-performance random number generators (RNG) and common interfaces for the Synopsis library. These generators are optimized for throughput and minimal latency, suitable for high-frequency sampling and hashing operations.

## Implementations

| Generator | Package | Notes |
| :--- | :--- | :--- |
| **Xorshift** | [`xorshift`](xorshift/README.md) | **Low-latency bitwise.** 64-bit state, extremely low latency. |
| **MWC** | [`mwc`](mwc/README.md) | Multiply-with-Carry. Fast float generation. |
| **Hardware** | [`rdrand`](rdrand/README.md) | **True hardware randomness.** Leverages Intel RDRAND instruction. |
| **GoRand** | [`gorand`](gorand/README.md) | Wrapper for `math/rand.Rand`. |

## Benchmarks (latency per op)

| Generator | `Uint64` | `Float64` |
| :--- | :--- | :--- |
| **Xorshift** | ~3.4 ns | ~3.5 ns |
| **MWC** | **~2.9 ns** | **~3.0 ns** |
| **GoRand** | ~6.9 ns | ~7.4 ns |
| **Hardware** | ~2330 ns | ~2320 ns |

## Concurrency

No implementation in this package (`mwc`, `xorshift`, `gorand`, `rdrand`) is safe for
concurrent use: `Uint64`/`Float64` advance mutable internal state with plain,
unsynchronized reads and writes. Callers that need concurrent draws must give each
goroutine its own `Source` rather than share one.

## RNG Utilities

The package also provides generic high-performance utilities for common random operations:

- **`Intn(src Source, n int) int`**: Generates a random integer in $[0, n)$ using the fast "high-bits of product" method.
- **`Shuffle[T any](src Source, values []T)`**: Generic in-place Fisher-Yates shuffle.

## Parameters

Every generator in this package (`gorand`, `mwc`, `rdrand`, `xorshift`) is built with
the same single-argument constructor shape, `New(seed uint64)`:

- **seed** (`uint64`): the initial state fed to the generator. The same seed always
  reproduces the exact same sequence of `Uint64`/`Float64` draws from a given
  generator, which is useful for deterministic tests and reproducible simulations;
  pass a value derived from real entropy (e.g. the current time, or
  [`rdrand`](rdrand/README.md)) when you want each run to produce a different
  sequence. Note that for `rdrand.Hardware`, `seed` only affects its internal MWC
  fallback — genuine `RDRAND` draws come from hardware entropy and are not
  reproducible regardless of `seed`.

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
