# bytevector

`bytevector` provides a concrete, high-performance implementation of the `Bitvector` interface backed by a raw byte slice (`[]byte`). This package enables efficient bitwise operations and dynamic bit-level manipulation, which are essential for streaming algorithms and succinct data structures.

## Core Structure

```go
type Bytevector struct {
	data []byte
	bits uint64
}
```

## Features

- **Succinct Storage**: Packs data down to exact bit configurations to minimize the memory footprint of hierarchical heavy hitters or cardinal sketches.
- **Fast Popcount & Search**: Leverages standard library optimization `math/bits` for lightning-fast hardware popcounts, leading zero counting (`LeadingZerosInRange`), and trailing zero counting (`TrailingZerosInRange`).
- **Dynamic Growth**: Supports arbitrary `SetRange` operations that dynamically resize the underlying byte slice as needed.
- **Offset Bounds Checking**: Rigorously guards all reads/writes with comprehensive boundary checks to prevent memory corruption or out-of-bounds panics.

## Parameters

- **size** (`uint64`): The total number of bits the vector should hold, passed to `New(size uint64) *Bytevector`. The backing `[]byte` slice is allocated up front to exactly fit this many bits (rounded up to the nearest byte), so a larger value means more memory reserved immediately; later `SetRange` calls past this size will grow the vector automatically, so `size` is really just a starting capacity rather than a hard ceiling.

## Usage Example

```go
package main

import (
	"fmt"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bytevector"
)

func main() {
	// Create a new bitvector of 128 bits
	bv := bytevector.New(128)

	// Write an 11-bit unsigned integer (e.g., 2045) at bit offset 15
	_, err := bv.SetUint16(15, 11, 2045)
	if err != nil {
		panic(err)
	}

	// Read the value back from the same offset
	val, err := bv.Uint16(15, 11)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Read value: %d\n", val) // Prints: Read value: 2045
}
```
