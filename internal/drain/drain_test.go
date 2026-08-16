package drain_test

import (
	"bytes"
	"io"
	"testing"

	"example.com/bodyleak/internal/drain"
)

type countingCloser struct {
	io.Reader
	closed int
}

func (c *countingCloser) Close() error {
	c.closed++
	return nil
}

func TestProcessCloses(t *testing.T) {
	cc := &countingCloser{Reader: bytes.NewBufferString("hi")}
	b, err := drain.Process(cc)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "hi" {
		t.Fatalf("got %q", b)
	}
	if cc.closed != 1 {
		t.Fatalf("Close called %d times", cc.closed)
	}
}
