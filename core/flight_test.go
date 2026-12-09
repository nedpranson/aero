package core

import (
	"path/filepath"
	"testing"
)

func TestAddFlightValidationAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "aero-data.json")
	airline, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	aircraft, err := airline.AddAircraft(Aircraft{
		ID: "N123", Model: "Boeing 737", EconomySeats: 138,
		BusinessSeats: 12, FuelConsumption: 2.4, MaxRange: 5400,
	})
	if err != nil {
		t.Fatal(err)
	}

	flight, err := airline.AddFlight(Flight{
		Number: "AA100", From: "Vilnius", To: "London", Distance: 1700,
		Date: "2026-12-20", Time: "10:30", AircraftID: aircraft.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := airline.AddFlight(Flight{
		Number: "aa100", From: "Other", To: "Place", Distance: 100,
		Date: "2026-12-21", Time: "11:30", AircraftID: aircraft.ID,
	}); err == nil {
		t.Fatal("added duplicate flight number")
	}

	if _, err := airline.AddFlight(Flight{
		Number: "AA200", From: "Vilnius", To: "London", Distance: 100,
		Date: "2026-12-21", Time: "11:30", AircraftID: "N404",
	}); err == nil {
		t.Fatal("added flight with unknown aircraft")
	}

	if _, err := airline.AddFlight(Flight{
		Number: "AA300", From: "Vilnius", To: "London", Distance: 5500,
		Date: "2026-12-22", Time: "12:30", AircraftID: aircraft.ID,
	}); err == nil {
		t.Fatal("added flight beyond aircraft range")
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.state.Flights) != 1 {
		t.Fatalf("reopened flights = %d, want 1", len(reopened.state.Flights))
	}
	if reopened.state.Flights[0] != flight {
		t.Fatalf("reopened flight = %+v, want %+v", reopened.state.Flights[0], flight)
	}
}
