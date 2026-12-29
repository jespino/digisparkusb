package ring

import "testing"

func TestBuffer(t *testing.T) {
	var b Buffer
	in, out := byte(0), byte(0)
	// Use different amounts, to wrap around at every position.
	for round := 0; round < 200; round++ {
		for i := 0; i < round%Size; i++ {
			if !b.Put(in) {
				t.Fatalf("round %d: full after %d bytes", round, i)
			}
			in++
		}
		if int(b.Used()) != round%Size || int(b.Free()) != Size-1-round%Size {
			t.Fatalf("round %d: used %d, free %d", round, b.Used(), b.Free())
		}
		for b.Used() != 0 {
			if p, c := b.Peek(), b.Get(); p != out || c != out {
				t.Fatalf("round %d: peek %d, get %d, want %d", round, p, c, out)
			}
			out++
		}
	}
	if in != out {
		t.Fatalf("put %d, got %d", in, out)
	}
}

func TestFullAndClear(t *testing.T) {
	var b Buffer
	for i := 0; i < Size-1; i++ {
		if !b.Put(byte(i)) {
			t.Fatalf("full after %d bytes", i)
		}
	}
	if b.Put(0) || b.Free() != 0 {
		t.Fatal("buffer should be full")
	}
	b.Clear()
	if b.Used() != 0 || !b.Put(1) || b.Get() != 1 {
		t.Fatal("buffer should be usable after Clear")
	}
}
