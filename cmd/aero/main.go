package main

import (
	"fmt"
	"os"

	"aero/cli"
)

func main() {
	err := cli.Run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "aero:", err)
		os.Exit(1)
	}
}
