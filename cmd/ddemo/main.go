package main

import (
	"fmt"
	"io"
	"strings"
	"example.com/bodyleak/internal/drain"
)

func main() {
	b, _ := drain.Process(io.NopCloser(strings.NewReader("x")))
	fmt.Println(string(b))
}
