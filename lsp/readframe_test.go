package lsp

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

// errUnexpectedRead fails every read past the header. It backs a frame
// whose header announces an oversized body: if readFrame ever
// allocates and reads the body, the read surfaces here.
var errUnexpectedRead = errors.New("lsp test: body read past the header")

// errReader fails every read.
type errReader struct{}

func (errReader) Read([]byte) (int, error) {
	return 0, errUnexpectedRead
}

// TestReadFrameRejectsOversizedBody checks the frame-size cap: a
// Content-Length one byte above maxFrameBytes is refused without the
// body being read, a small well-formed frame still parses, and an
// over-long header line is refused.
func TestReadFrameRejectsOversizedBody(t *testing.T) {
	// 1. Oversized announced body: the header is well-formed, so the
	// header loop succeeds; the cap check must fire before any body
	// allocation. The reader fails the test if anything reads past
	// the header.
	oversized := fmt.Sprintf("Content-Length: %d\r\n\r\n", maxFrameBytes+1)
	c := NewClient(io.MultiReader(strings.NewReader(oversized), errReader{}), io.Discard)
	body, err := c.readFrame()
	if err == nil {
		t.Fatalf("readFrame accepted Content-Length %d (cap %d)", maxFrameBytes+1, maxFrameBytes)
	}
	if body != nil {
		t.Fatalf("readFrame returned %d body bytes despite rejecting the frame", len(body))
	}
	msg := err.Error()
	if !strings.Contains(msg, fmt.Sprint(maxFrameBytes+1)) {
		t.Errorf("error should name the announced size %d: %v", maxFrameBytes+1, err)
	}
	if !strings.Contains(msg, fmt.Sprint(maxFrameBytes)) {
		t.Errorf("error should name the cap %d: %v", maxFrameBytes, err)
	}
}

// 2. A small well-formed frame still parses.
func TestReadFrameSmallFrameStillParses(t *testing.T) {
	payload := []byte(`{"jsonrpc":"2.0","id":1,"result":{}}`)
	wire := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(payload)) + string(payload)
	c := NewClient(strings.NewReader(wire), io.Discard)
	body, err := c.readFrame()
	if err != nil {
		t.Fatalf("readFrame on a well-formed frame: %v", err)
	}
	if !bytes.Equal(body, payload) {
		t.Fatalf("body: got %q want %q", body, payload)
	}
}

// 3. A header line longer than the 8 KiB cap is refused before the
// blank line, without consuming the body.
func TestReadFrameRejectsOverLongHeaderLine(t *testing.T) {
	longLine := "X-Extra: " + strings.Repeat("a", maxHeaderLineBytes)
	wire := "Content-Length: 2\r\n" + longLine + "\r\n\r\n{}"
	c := NewClient(strings.NewReader(wire), io.Discard)
	body, err := c.readFrame()
	if err == nil {
		t.Fatalf("readFrame accepted a %d-byte header line (cap %d)", len(longLine), maxHeaderLineBytes)
	}
	if body != nil {
		t.Fatalf("readFrame returned %d body bytes despite rejecting the header", len(body))
	}
}

// 4. More than maxHeaderLines header lines before the blank line is
// refused.
func TestReadFrameRejectsTooManyHeaderLines(t *testing.T) {
	var wire strings.Builder
	wire.WriteString("Content-Length: 2\r\n")
	for i := 0; i < maxHeaderLines; i++ {
		fmt.Fprintf(&wire, "X-Filler-%d: v\r\n", i)
	}
	wire.WriteString("\r\n{}")
	c := NewClient(strings.NewReader(wire.String()), io.Discard)
	body, err := c.readFrame()
	if err == nil {
		t.Fatalf("readFrame accepted %d header lines (cap %d)", maxHeaderLines, maxHeaderLines)
	}
	if body != nil {
		t.Fatalf("readFrame returned %d body bytes despite rejecting the header", len(body))
	}
}
