package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"aero/core"
)

func runPassenger(args []string) error {
	if len(args) == 0 || isHelp(args[0]) {
		printHelp("passenger")
		return nil
	}

	if args[0] != "add" {
		return fmt.Errorf("unknown passenger command %q", args[0])
	}

	return runPassengerAdd(args[1:])
}

func runPassengerAdd(args []string) error {
	fs := flag.NewFlagSet("passenger add", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var passenger core.Passenger

	passengerFlags(fs, &passenger)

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

	passenger, err = airline.AddPassenger(passenger)
	if err != nil {
		return err
	}

	fmt.Printf("Added passenger %s %s (%s).\n",
		passenger.FirstName, passenger.LastName, passenger.DocumentNumber)

	return nil
}

func passengerFlags(fs *flag.FlagSet, passenger *core.Passenger) {
	fs.StringVar(&passenger.FirstName, "first", "", "")
	fs.StringVar(&passenger.LastName, "last", "", "")
	fs.StringVar(&passenger.DocumentNumber, "document", "", "")
	fs.StringVar(&passenger.BirthDate, "birth", "", "")
}
