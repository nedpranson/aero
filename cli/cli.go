package cli

import (
	_ "embed"
	"fmt"
)

//go:embed help.txt
var help string

func Run(args []string) error {
	if len(args) == 0 || args[0] == "--help" {
		fmt.Print(help)
		return nil
	}
	return fmt.Errorf("unknown command %q; run 'aero --help'", args[0])
}
