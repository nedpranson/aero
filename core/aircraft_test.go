package core

import (
	"path/filepath"
	"testing"
)

func TestAddAircraftPersists(t *testing.T) {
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
	if aircraft.TotalSeats() != 150 {
		t.Fatalf("total seats = %d, want 150", aircraft.TotalSeats())
	}

	if _, err := airline.AddAircraft(Aircraft{
		ID: "n123", Model: "Duplicate", EconomySeats: 1,
		FuelConsumption: 1, MaxRange: 100,
	}); err == nil {
		t.Fatal("added duplicate aircraft ID")
	}
	if _, err := airline.AddAircraft(Aircraft{
		ID: "N0", Model: "No Seats", FuelConsumption: 1, MaxRange: 100,
	}); err == nil {
		t.Fatal("added aircraft with no seats")
	}
	if _, err := airline.AddAircraft(Aircraft{
		ID: "N151", Model: "Too Big", EconomySeats: 151,
		FuelConsumption: 1, MaxRange: 100,
	}); err == nil {
		t.Fatal("added aircraft with more than 150 seats")
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.state.Aircraft) != 1 {
		t.Fatalf("reopened aircraft = %d, want 1", len(reopened.state.Aircraft))
	}
	got := reopened.state.Aircraft[0]
	if got != aircraft {
		t.Fatalf("reopened aircraft = %+v, want %+v", got, aircraft)
	}
}
