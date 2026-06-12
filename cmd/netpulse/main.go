package main

import (
	"fmt"
	"os"

	"netpulse/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "configuration error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("netpulse starting on %s in %s mode\n", cfg.HTTPAddr, cfg.Environment)
}
