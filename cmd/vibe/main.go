package main

import (
	"fmt"

	"github.com/BoNzO/vibe-boilerplate-go/internal/health"
)

func main() {
	h := health.Check(0)
	fmt.Printf("ok=%v runtime=%s ts=%d\n", h.OK, h.Runtime, h.TS)
}
