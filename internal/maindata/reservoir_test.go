package maindata

import (
	"io"
	"testing"
)

type sliceReader struct{ b []byte }

func (s *sliceReader) ReadFull(p []byte) (int, error) {
	n := copy(p, s.b)
	s.b = s.b[n:]
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

func TestReadMissingReservoir(t *testing.T) {
	// First frame after seek: prev is nil, offset > 0 -> missing = true, bytes kept.
	m1, missing, err := read(&sliceReader{b: []byte{1, 2, 3, 4}}, nil, 4, 2)
	if err != nil {
		t.Fatalf("read(nil prev) error = %v", err)
	}
	if !missing {
		t.Fatalf("read(nil prev) missing = false, want true")
	}
	if m1.LenInBytes() != 4 {
		t.Fatalf("m1.LenInBytes() = %d, want 4", m1.LenInBytes())
	}

	// Next frame needs 2 bytes from reservoir -> now satisfied.
	m2, missing, err := read(&sliceReader{b: []byte{5, 6}}, m1, 2, 2)
	if err != nil {
		t.Fatalf("read(with prev) error = %v", err)
	}
	if missing {
		t.Fatalf("read(with prev) missing = true, want false")
	}
	if m2.LenInBytes() != 4 {
		t.Fatalf("m2.LenInBytes() = %d, want 4", m2.LenInBytes())
	}
}
