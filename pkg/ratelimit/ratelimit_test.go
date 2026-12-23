package ratelimit

import (
	"bytes"
	"io"
	"testing"

	"golang.org/x/time/rate"
)

// A rate limit smaller than the proxy's 1024-byte copy buffer gives a burst
// smaller than a single read or write. It must still pass all the data through.
func TestReaderBurstSmallerThanRead(t *testing.T) {
	data := bytes.Repeat([]byte("a"), 100)
	limiter := rate.NewLimiter(rate.Limit(1e9), 10)
	r := NewReader(bytes.NewReader(data), limiter)

	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("ReadAll: %v (read %d of %d bytes)", err, len(got), len(data))
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("got %d bytes, want %d", len(got), len(data))
	}
}

func TestWriterBurstSmallerThanWrite(t *testing.T) {
	data := bytes.Repeat([]byte("a"), 100)
	var out bytes.Buffer
	limiter := rate.NewLimiter(rate.Limit(1e9), 10)
	w := NewWriter(&out, limiter)

	n, err := w.Write(data)
	if err != nil {
		t.Fatalf("Write: %v (reported %d bytes, underlying got %d)", err, n, out.Len())
	}
	if n != len(data) || !bytes.Equal(out.Bytes(), data) {
		t.Fatalf("wrote %d, underlying got %d, want %d", n, out.Len(), len(data))
	}
}
