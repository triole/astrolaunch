package launch

import "testing"

func TestCappedBufferKeepsFullWriteAndCapsStorage(t *testing.T) {
	b := cappedBuffer{limit: 4}
	n, err := b.Write([]byte("abcdef"))
	if err != nil {
		t.Fatalf("Write error: %v", err)
	}
	if n != 6 {
		t.Fatalf("Write returned %d, want 6", n)
	}
	if got := b.String(); got != "abcd" {
		t.Fatalf("buffer = %q, want %q", got, "abcd")
	}

	if _, err := b.Write([]byte("gh")); err != nil {
		t.Fatalf("second Write error: %v", err)
	}
	if got := b.String(); got != "abcd" {
		t.Fatalf("buffer after second write = %q, want %q", got, "abcd")
	}
}
