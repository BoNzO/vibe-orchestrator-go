package main

import (
	"os"

	"github.com/BoNzO/vibe-boilerplate-go/internal/phaseb"
)

func main() { os.Exit(phaseb.Main(os.Args[1:], os.Stdout, os.Stderr)) }
