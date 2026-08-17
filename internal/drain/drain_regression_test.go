package drain_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"example.com/bodyleak/internal/drain"
)

// errReader is a Reader whose Read always fails after optionally emitting
// some bytes, letting us assert that Process still closes the ReadCloser and
// propagates the read error.
type errReader struct {
	buf    *bytes.Buffer
	err    error
	closed int
}

func (e *errReader) Read(p []byte) (int, error) {
	if e.err == nil {
		return e.buf.Read(p)
	}
	n, _ := e.buf.Read(p)
	if n == 0 {
		return 0, e.err
	}
	return n, nil
}

func (e *errReader) Close() error {
	e.closed++
	return nil
}

// Regression: Process must close the ReadCloser exactly once even when the
// underlying read errors out, and the read error must reach the caller.
func TestProcessClosesOnError(t *testing.T) {
	want := errors.New("boom")
	rc := &errReader{buf: bytes.NewBufferString("partial"), err: want}

	b, err := drain.Process(rc)
	if !errors.Is(err, want) {
		t.Fatalf("got err %v, want %v", err, want)
	}
	if string(b) != "partial" {
		t.Fatalf("got %q, want %q", b, "partial")
	}
	if rc.closed != 1 {
		t.Fatalf("Close called %d times, want 1", rc.closed)
	}
}

// Regression: Process must close even for an empty reader, and return no
// data / no error.
func TestProcessClosesEmpty(t *testing.T) {
	rc := &countingCloser{Reader: bytes.NewBuffer(nil)}

	b, err := drain.Process(rc)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 0 {
		t.Fatalf("got %q, want empty", b)
	}
	if rc.closed != 1 {
		t.Fatalf("Close called %d times, want 1", rc.closed)
	}
}

// Regression: a ReadCloser that is already at EOF on first Read must still be
// closed by Process.
func TestProcessClosesImmediateEOF(t *testing.T) {
	rc := &countingCloser{Reader: io.LimitReader(bytes.NewBufferString("x"), 0)}

	b, err := drain.Process(rc)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 0 {
		t.Fatalf("got %q, want empty", b)
	}
	if rc.closed != 1 {
		t.Fatalf("Close called %d times, want 1", rc.closed)
	}
}
