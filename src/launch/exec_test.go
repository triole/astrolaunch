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
	if !b.Truncated() {
		t.Fatal("buffer did not report truncation")
	}

	if _, err := b.Write([]byte("gh")); err != nil {
		t.Fatalf("second Write error: %v", err)
	}
	if got := b.String(); got != "abcd" {
		t.Fatalf("buffer after second write = %q, want %q", got, "abcd")
	}
	if !b.Truncated() {
		t.Fatal("buffer lost its truncation state")
	}
}

func TestCappedBufferDoesNotMarkWithinLimit(t *testing.T) {
	b := cappedBuffer{limit: 4}
	if _, err := b.Write([]byte("abcd")); err != nil {
		t.Fatalf("Write error: %v", err)
	}
	if b.Truncated() {
		t.Fatal("buffer reported truncation for output at the limit")
	}
}
