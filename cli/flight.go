package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"aero/core"
)

func runFlight(args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		printHelp("flight")
		return nil
	}

	if args[0] != "add" {
		return fmt.Errorf("unknown flight command %q", args[0])
	}

	return runFlightAdd(args[1:])
}

func runFlightAdd(args []string) error {
	fs := flag.NewFlagSet("flight add", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var flight core.Flight

	flightFlags(fs, &flight)

	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}

	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}

	airline, err := open()
	if err != nil {
		return err
	}

	flight, err = airline.AddFlight(flight)
	if err != nil {
		return err
	}

	fmt.Printf("Added flight %s: %s -> %s on %s at %s.\n",
		flight.Number, flight.From, flight.To, flight.Date, flight.Time)

	return nil
}

func flightFlags(fs *flag.FlagSet, flight *core.Flight) {
	fs.StringVar(&flight.Number, "number", "", "")
	fs.StringVar(&flight.From, "from", "", "")
	fs.StringVar(&flight.To, "to", "", "")
	fs.Float64Var(&flight.Distance, "distance", 0, "")
	fs.StringVar(&flight.Date, "date", "", "")
	fs.StringVar(&flight.Time, "time", "", "")
	fs.StringVar(&flight.AircraftID, "aircraft", "", "")
}
