package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"aero/core"
)

const dataFile = "aero-data.json"

func open() (*core.Airline, error) {
	return core.Open(dataFile)
}

func runAircraftAdd(args []string) error {
	fs := flag.NewFlagSet("aircraft add", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var aircraft core.Aircraft

	fs.StringVar(&aircraft.ID, "id", "", "")
	fs.StringVar(&aircraft.Model, "model", "", "")
	fs.IntVar(&aircraft.EconomySeats, "economy", 0, "")
	fs.IntVar(&aircraft.BusinessSeats, "business", 0, "")
	fs.Float64Var(&aircraft.FuelConsumption, "fuel", 0, "")
	fs.Float64Var(&aircraft.MaxRange, "range", 0, "")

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

	aircraft, err = airline.AddAircraft(aircraft)
	if err != nil {
		return err
	}

	fmt.Printf("Added aircraft %s (%s), %d seats, range %g km.\n",
		aircraft.ID, aircraft.Model, aircraft.TotalSeats(), aircraft.MaxRange)

	return nil
}
