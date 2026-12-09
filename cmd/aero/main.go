package main

import (
	"fmt"
	"os"

	"aero/cli"
)

func main() {
	if err := cli.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "aero:", err)
		os.Exit(1)
	}
}
