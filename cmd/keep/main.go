package main

import (
	"os"

	"go.majorcontext.com/keep/cmd/keep/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
