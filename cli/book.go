package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

func runBook(args []string) error {
	if len(args) > 0 && isHelp(args[0]) {
		printHelp("book")
		return nil
	}

	fs := flag.NewFlagSet("book", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var document, flightNumber, class string

	fs.StringVar(&document, "passenger", "", "")
	fs.StringVar(&flightNumber, "flight", "", "")
	fs.StringVar(&class, "class", "", "")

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

	reservation, err := airline.BookTicket(document, flightNumber, class)
	if err != nil {
		return err
	}

	fmt.Printf("Booked %s: flight %s, %s, seat %s, €%.2f.\n",
		reservation.Number, reservation.FlightNumber, reservation.Class,
		reservation.Seat, reservation.Price)

	return nil
}
