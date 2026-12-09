package cli

import "fmt"

func Run(args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		printHelp("aero")
		return nil
	}

	switch args[0] {
	case "help":
		return runHelp(args[1:])
	case "aircraft":
		return runAircraft(args[1:])
	case "flight":
		return runFlight(args[1:])
	case "passenger":
		return runPassenger(args[1:])
	case "book":
		return printHelpIfRequested(args[1:], "book")
	case "cancel":
		return printHelpIfRequested(args[1:], "cancel")
	case "reservations":
		return printHelpIfRequested(args[1:], "reservations")
	case "stats":
		return printHelpIfRequested(args[1:], "stats")
	default:
		return fmt.Errorf("unknown command %q; run 'aero help'", args[0])
	}
}

func runHelp(args []string) error {
	if len(args) == 0 {
		printHelp("aero")
		return nil
	}

	switch args[0] {
	case "aircraft", "flight", "passenger", "book", "cancel", "reservations", "stats":
		printHelp(args[0])
		return nil
	default:
		return fmt.Errorf("unknown command %q; run 'aero help'", args[0])
	}
}

func runAircraft(args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		printHelp("aircraft")
		return nil
	}

	switch args[0] {
	case "add":
		return runAircraftAdd(args[1:])
	case "edit", "remove", "search":
		return nil
	default:
		return fmt.Errorf("unknown aircraft command %q", args[0])
	}
}

func runFlight(args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		printHelp("flight")
		return nil
	}

	if args[0] != "add" {
		return fmt.Errorf("unknown flight command %q", args[0])
	}

	return nil
}

func runPassenger(args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		printHelp("passenger")
		return nil
	}

	if args[0] != "add" {
		return fmt.Errorf("unknown passenger command %q", args[0])
	}

	return nil
}
