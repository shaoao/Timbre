package player

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestSeekEndDoesNotFailOn416(t *testing.T) {
	data := bytes.Repeat([]byte("timbre"), 200) // 1200 bytes
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		size := int64(len(data))
		w.Header().Set("Accept-Ranges", "bytes")
		start, end := int64(0), size-1
		if raw := r.Header.Get("Range"); raw != "" {
			if _, err := fmt.Sscanf(raw, "bytes=%d-%d", &start, &end); err != nil {
				if _, err := fmt.Sscanf(raw, "bytes=%d-", &start); err != nil {
					start = 0
				}
				end = size - 1
			}
			if start >= size {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", size))
				w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
				return
			}
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, size))
			w.Header().Set("Content-Length", strconv.FormatInt(end-start+1, 10))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(data[start : end+1])
			return
		}
		w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
		_, _ = w.Write(data)
	}))
	defer srv.Close()

	s := newHTTPSeeker(srv.URL)
	end, err := s.Seek(0, io.SeekEnd)
	if err != nil {
		t.Fatalf("seek end: %v", err)
	}
	if end != int64(len(data)) {
		t.Fatalf("end = %d, want %d", end, len(data))
	}
	// Reading at EOF must return EOF, not a 416 error.
	buf := make([]byte, 8)
	if n, err := s.Read(buf); n != 0 || err != io.EOF {
		t.Fatalf("read at end = %d, %v", n, err)
	}

	if _, err := s.Seek(100, io.SeekStart); err != nil {
		t.Fatalf("seek 100: %v", err)
	}
	if _, err := io.ReadFull(s, buf); err != nil {
		t.Fatalf("read after seek: %v", err)
	}
	if !bytes.Equal(buf, data[100:108]) {
		t.Fatalf("read wrong bytes: %q", buf)
	}
}

func TestContentRangeTotal(t *testing.T) {
	cases := map[string]int64{
		"bytes 0-1/1234": 1234,
		"bytes */5678":   5678,
		"":               -1,
		"bytes 0-1/*":    -1,
	}
	for in, want := range cases {
		if got := contentRangeTotal(in); got != want {
			t.Fatalf("contentRangeTotal(%q) = %d, want %d", in, got, want)
		}
	}
}
