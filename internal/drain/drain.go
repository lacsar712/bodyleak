package drain

import "io"

// Process reads all of rc. Caller must not need to close afterwards;
// Process owns closing.
func Process(rc io.ReadCloser) ([]byte, error) {
	return io.ReadAll(rc)
}
