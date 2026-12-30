package main

import (
	"os"

	"github.com/Amoyaw-Curtis/wt/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
