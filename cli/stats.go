package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

func runStats(args []string) error {
	if len(args) > 0 && isHelp(args[0]) {
		printHelp("stats")
		return nil
	}

	fs := flag.NewFlagSet("stats", flag.ContinueOnError)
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

	stats := airline.Statistics()

	if stats.MostProfitableFlight == nil {
		fmt.Println("Most profitable flight: none")
	} else {
		fmt.Printf("Most profitable flight: %s (%s), €%.2f\n",
			stats.MostProfitableFlight.FlightNumber, stats.MostProfitableFlight.Route,
			stats.MostProfitableFlight.Revenue)
	}

	if stats.MostPopularRoute == nil {
		fmt.Println("Most popular route: none")
	} else {
		fmt.Printf("Most popular route: %s -> %s (%d)\n",
			stats.MostPopularRoute.From, stats.MostPopularRoute.To,
			stats.MostPopularRoute.Bookings)
	}

	fmt.Printf("Average occupancy: %.1f%%\n", stats.AverageOccupancy*100)
	fmt.Printf("Total revenue: €%.2f\n", stats.TotalRevenue)

	if stats.MostFrequentPassenger == nil {
		fmt.Println("Passenger with most flights: none")
	} else {
		passenger := stats.MostFrequentPassenger.Passenger
		fmt.Printf("Passenger with most flights: %s %s (%d)\n",
			passenger.FirstName, passenger.LastName, stats.MostFrequentPassenger.Flights)
	}

	return nil
}
