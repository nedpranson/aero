package core

import (
	"path/filepath"
	"testing"
)

func TestAddPassengerValidationAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "aero-data.json")
	airline, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	passenger, err := airline.AddPassenger(Passenger{
		FirstName: "Jane", LastName: "Doe", DocumentNumber: "P123456", BirthDate: "1990-04-12",
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := airline.AddPassenger(Passenger{
		FirstName: "Other", LastName: "Person", DocumentNumber: "p123456", BirthDate: "1991-01-01",
	}); err == nil {
		t.Fatal("added duplicate passenger document")
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.state.Passengers) != 1 {
		t.Fatalf("reopened passengers = %d, want 1", len(reopened.state.Passengers))
	}
	if reopened.state.Passengers[0] != passenger {
		t.Fatalf("reopened passenger = %+v, want %+v", reopened.state.Passengers[0], passenger)
	}
}
