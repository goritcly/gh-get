package main

import (
	"fmt"
	"os"

	"github.com/goritcly/gh-get/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "gh-get:", err)
		os.Exit(1)
	}
}