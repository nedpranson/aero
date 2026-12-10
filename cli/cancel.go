package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

func runCancel(args []string) error {
	if len(args) > 0 && isHelp(args[0]) {
		printHelp("cancel")
		return nil
	}

	fs := flag.NewFlagSet("cancel", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}

	if fs.NArg() != 1 {
		return fmt.Errorf("usage: aero cancel RESERVATION_NUMBER")
	}

	airline, err := open()
	if err != nil {
		return err
	}

	reservation, err := airline.CancelReservation(fs.Arg(0))
	if err != nil {
		return err
	}

	fmt.Printf("Cancelled %s (flight %s, seat %s).\n",
		reservation.Number, reservation.FlightNumber, reservation.Seat)

	return nil
}
