package fit

// bits provides bit-level operations for component field expansion.
// It supports values up to 2040 bits (255 bytes), which covers all
// FIT component expansion needs.
type bits struct {
	store [32]uint64 // 32 * 64 = 2048 bits
	size  uint64     // Number of valid bits in store
}

// makeBits creates a bits value from a uint64.
func makeBitsFromUint64(v uint64) bits {
	return bits{store: [32]uint64{v}, size: 64}
}

// makeBitsFromSlice creates a bits value from a byte slice.
func makeBitsFromSlice(data []byte) bits {
	var b bits
	for i, byteVal := range data {
		bitOffset := i * 8
		b.store[bitOffset>>6] |= uint64(byteVal) << (bitOffset & 63)
	}
	b.size = uint64(len(data)) * 8
	return b
}

// Pull extracts a value of the specified bit width from the front of the bits.
// Returns the extracted value and true if successful.
func (b *bits) Pull(bitsize uint8) (uint64, bool) {
	if b.size == 0 {
		return 0, false
	}

	// Saturating subtraction to prevent underflow
	size := b.size - uint64(bitsize)
	b.size = size &^ (uint64(int64(size)>>63) &^ uint64(0))

	mask := uint64(1<<bitsize) - 1
	val := b.store[0] & mask
	b.store[0] >>= bitsize

	// Propagate bits from higher words
	for i := 1; i < 32; i++ {
		if b.store[i] == 0 {
			continue
		}
		hi := b.store[i] & mask
		lo := hi << (64 - bitsize)
		b.store[i-1] |= lo
		b.store[i] >>= bitsize
	}

	return val, true
}

// Size returns the number of valid bits remaining.
func (b *bits) Size() uint64 {
	return b.size
}
