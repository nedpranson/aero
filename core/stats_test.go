package core

import (
	"path/filepath"
	"testing"
)

func TestStatistics(t *testing.T) {
	path := filepath.Join(t.TempDir(), "aero-data.json")
	airline, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	aircraft, err := airline.AddAircraft(Aircraft{
		ID: "N123", Model: "Boeing 737", EconomySeats: 3,
		BusinessSeats: 1, FuelConsumption: 2.4, MaxRange: 5400,
	})
	if err != nil {
		t.Fatal(err)
	}

	flights := []Flight{
		{Number: "AA100", From: "Vilnius", To: "London", Distance: 1000,
			Date: "2026-12-20", Time: "10:30", AircraftID: aircraft.ID},
		{Number: "BB200", From: "Vilnius", To: "Paris", Distance: 2000,
			Date: "2026-12-21", Time: "11:30", AircraftID: aircraft.ID},
	}
	for _, flight := range flights {
		if _, err := airline.AddFlight(flight); err != nil {
			t.Fatal(err)
		}
	}

	documents := []string{"P1", "P2", "P3", "P4"}
	for _, document := range documents {
		_, err := airline.AddPassenger(Passenger{
			FirstName: "Person", LastName: document,
			DocumentNumber: document, BirthDate: "1990-04-12",
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	bookings := []struct {
		document, flight, class string
	}{
		{"P1", "AA100", "economy"},
		{"P2", "AA100", "economy"},
		{"P4", "AA100", "economy"},
		{"P3", "BB200", "economy"},
		{"P1", "BB200", "business"},
	}
	for _, booking := range bookings {
		if _, err := airline.BookTicket(booking.document, booking.flight, booking.class); err != nil {
			t.Fatal(err)
		}
	}

	stats := airline.Statistics()

	if stats.TotalRevenue != 1080 {
		t.Fatalf("total revenue = %v, want 1080", stats.TotalRevenue)
	}
	if stats.MostProfitableFlight == nil ||
		stats.MostProfitableFlight.FlightNumber != "BB200" ||
		stats.MostProfitableFlight.Revenue != 720 {
		t.Fatalf("most profitable flight = %+v, want BB200 with 720", stats.MostProfitableFlight)
	}
	if stats.MostPopularRoute == nil ||
		stats.MostPopularRoute.From != "Vilnius" ||
		stats.MostPopularRoute.To != "London" ||
		stats.MostPopularRoute.Bookings != 3 {
		t.Fatalf("most popular route = %+v, want Vilnius -> London with 3", stats.MostPopularRoute)
	}
	if stats.AverageOccupancy != 0.625 {
		t.Fatalf("average occupancy = %v, want 0.625", stats.AverageOccupancy)
	}
	if stats.MostFrequentPassenger == nil ||
		stats.MostFrequentPassenger.Passenger.DocumentNumber != "P1" ||
		stats.MostFrequentPassenger.Flights != 2 {
		t.Fatalf("most frequent passenger = %+v, want P1 with 2 flights", stats.MostFrequentPassenger)
	}
}
