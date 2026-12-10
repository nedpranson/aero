package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

func runReservations(args []string) error {
	if len(args) > 0 && isHelp(args[0]) {
		printHelp("reservations")
		return nil
	}

	fs := flag.NewFlagSet("reservations", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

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

	reservations := airline.Reservations()
	if len(reservations) == 0 {
		fmt.Println("No reservations.")
		return nil
	}

	for _, reservation := range reservations {
		fmt.Printf("%s\t%s\t%s\t%s\t%s\t€%.2f\n",
			reservation.Number, reservation.PassengerDocument, reservation.FlightNumber,
			reservation.Class, reservation.Seat, reservation.Price)
	}

	return nil
}
