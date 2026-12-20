package main

import (
	"os"

	"github.com/xaviatwork/greeter/cmd"
)

func main() {
	if err := cmd.NewRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}
