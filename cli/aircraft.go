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

	aircraftFlags(fs, &aircraft)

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

func runAircraftEdit(args []string) error {
	fs := flag.NewFlagSet("aircraft edit", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var aircraft core.Aircraft

	aircraftFlags(fs, &aircraft)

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

	aircraft, err = airline.EditAircraft(aircraft)
	if err != nil {
		return err
	}

	fmt.Printf("Updated aircraft %s (%s), %d seats, range %g km.\n",
		aircraft.ID, aircraft.Model, aircraft.TotalSeats(), aircraft.MaxRange)

	return nil
}

func runAircraftRemove(args []string) error {
	fs := flag.NewFlagSet("aircraft remove", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	id := fs.String("id", "", "")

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

	aircraft, err := airline.RemoveAircraft(*id)
	if err != nil {
		return err
	}

	fmt.Printf("Removed aircraft %s.\n", aircraft.ID)

	return nil
}

func runAircraftSearch(args []string) error {
	fs := flag.NewFlagSet("aircraft search", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return err
	}

	if fs.NArg() != 1 {
		return fmt.Errorf("usage: aero aircraft search MODEL")
	}

	airline, err := open()
	if err != nil {
		return err
	}

	matches := airline.SearchAircraft(fs.Arg(0))
	if len(matches) == 0 {
		fmt.Printf("No aircraft matching %q.\n", fs.Arg(0))
		return nil
	}

	for _, aircraft := range matches {
		fmt.Printf("%s\t%s\teconomy %d\tbusiness %d\tfuel %g\trange %g km\n",
			aircraft.ID, aircraft.Model, aircraft.EconomySeats,
			aircraft.BusinessSeats, aircraft.FuelConsumption, aircraft.MaxRange)
	}

	return nil
}

func aircraftFlags(fs *flag.FlagSet, aircraft *core.Aircraft) {
	fs.StringVar(&aircraft.ID, "id", "", "")
	fs.StringVar(&aircraft.Model, "model", "", "")
	fs.IntVar(&aircraft.EconomySeats, "economy", 0, "")
	fs.IntVar(&aircraft.BusinessSeats, "business", 0, "")
	fs.Float64Var(&aircraft.FuelConsumption, "fuel", 0, "")
	fs.Float64Var(&aircraft.MaxRange, "range", 0, "")
}
