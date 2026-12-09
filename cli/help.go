package cli

import (
	"embed"
	"fmt"
)

//go:embed help/*.txt
var helpFiles embed.FS

func printHelp(name string) {
	path := "help/" + name + ".txt"
	text, err := helpFiles.ReadFile(path)
	if err != nil {
		panic(fmt.Sprintf("missing help text %s: %v", path, err))
	}
	fmt.Print(string(text))
}

func isHelp(arg string) bool {
	return arg == "-h" || arg == "--help"
}

func printHelpIfRequested(args []string, name string) error {
	if len(args) > 0 && isHelp(args[0]) {
		printHelp(name)
	}
	return nil
}
