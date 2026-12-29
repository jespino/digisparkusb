// Package ring implements a small byte queue for chips with very little memory.
package ring

// Size is the size of a Buffer. It can hold one byte less than this.
const Size = 64 // must be a power of two

// Buffer is a queue of bytes. The zero value is an empty queue.
type Buffer struct {
	data       [Size]byte
	head, tail uint8
}

// Used returns the number of bytes in the queue.
func (b *Buffer) Used() uint8 {
	return (b.head - b.tail) % Size
}

// Free returns the number of bytes that can be added to the queue.
func (b *Buffer) Free() uint8 {
	return Size - 1 - b.Used()
}

// Put adds a byte. It returns false if the queue is full.
func (b *Buffer) Put(c byte) bool {
	next := (b.head + 1) % Size
	if next == b.tail {
		return false
	}
	b.data[b.head%Size] = c
	b.head = next
	return true
}

// Peek returns the oldest byte. The queue must not be empty.
func (b *Buffer) Peek() byte {
	return b.data[b.tail%Size]
}

// Get removes the oldest byte. The queue must not be empty.
func (b *Buffer) Get() byte {
	c := b.data[b.tail%Size]
	b.tail = (b.tail + 1) % Size
	return c
}

// Clear removes all bytes.
func (b *Buffer) Clear() {
	b.tail = b.head
}
