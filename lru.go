package fit

import (
	"bytes"
)

// Lru is an opinionated local message number redefiner.
// It caches message definitions and reuses local message numbers
// for identical definitions, mimicking LRU behavior.
type Lru struct {
	items [][]byte
	bucket []byte
}

// NewLru creates a new LRU cache with the given size.
func NewLru(size int) *Lru {
	l := &Lru{}
	l.Reset(size)
	return l
}

// Reset resets the LRU with a new size.
func (l *Lru) Reset(size int) {
	if size > len(l.items) {
		oldItems := l.items
		l.items = make([][]byte, size)
		copy(l.items, oldItems)
		l.bucket = make([]byte, 0, size)
		return
	}
	l.bucket = l.bucket[:0]
	l.items = l.items[:size]
}

// Put looks up an item and returns its index.
// If found, marks it as recently used.
// If not found and cache is full, replaces the least recently used item.
// Returns (index, isNewItem).
func (l *Lru) Put(item []byte) (byte, bool) {
	if idx := l.bucketIndex(item); idx != -1 {
		return l.markRecent(idx), false
	}
	if len(l.bucket) == len(l.items) {
		return l.replaceLRU(item), true
	}
	itemIndex := byte(len(l.bucket))
	l.bucket = append(l.bucket, itemIndex)
	l.storeAt(item, itemIndex)
	return itemIndex, true
}

func (l *Lru) markRecent(bucketIndex int) byte {
	itemIndex := l.bucket[bucketIndex]
	l.bucket = append(l.bucket[:bucketIndex], l.bucket[bucketIndex+1:]...)
	l.bucket = append(l.bucket, itemIndex)
	return itemIndex
}

func (l *Lru) replaceLRU(item []byte) byte {
	itemIndex := l.bucket[0]
	copy(l.bucket, l.bucket[1:])
	l.bucket[len(l.bucket)-1] = itemIndex
	l.storeAt(item, itemIndex)
	return itemIndex
}

func (l *Lru) storeAt(item []byte, itemIndex byte) {
	if cap(l.items[itemIndex]) < len(item) {
		l.items[itemIndex] = make([]byte, len(item))
	} else {
		l.items[itemIndex] = l.items[itemIndex][:len(item)]
	}
	copy(l.items[itemIndex], item)
}

func (l *Lru) bucketIndex(item []byte) int {
	for i := len(l.bucket) - 1; i >= 0; i-- {
		cur := l.bucket[i]
		if bytes.Equal(l.items[cur], item) {
			return i
		}
	}
	return -1
}
