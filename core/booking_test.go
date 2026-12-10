package core

import (
	"path/filepath"
	"testing"
)

func TestBookAndCancelPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "aero-data.json")
	airline, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}

	aircraft, err := airline.AddAircraft(Aircraft{
		ID: "N123", Model: "Boeing 737", EconomySeats: 1,
		BusinessSeats: 1, FuelConsumption: 2.4, MaxRange: 5400,
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = airline.AddFlight(Flight{
		Number: "AA100", From: "Vilnius", To: "London", Distance: 1000,
		Date: "2026-12-20", Time: "10:30", AircraftID: aircraft.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = airline.AddPassenger(Passenger{
		FirstName: "Jane", LastName: "Doe", DocumentNumber: "P123456", BirthDate: "1990-04-12",
	})
	if err != nil {
		t.Fatal(err)
	}

	economy, err := airline.BookTicket("P123456", "AA100", "economy")
	if err != nil {
		t.Fatal(err)
	}
	if economy.Number != "R000001" || economy.Seat != "1B" || economy.Price != 120 {
		t.Fatalf("economy reservation = %+v", economy)
	}

	business, err := airline.BookTicket("P123456", "AA100", "business")
	if err != nil {
		t.Fatal(err)
	}
	if business.Number != "R000002" || business.Seat != "1A" || business.Price != 240 {
		t.Fatalf("business reservation = %+v", business)
	}

	if _, err := airline.BookTicket("P123456", "AA100", "economy"); err == nil {
		t.Fatal("booked a sold-out economy seat")
	}
	if _, err := airline.BookTicket("P000000", "AA100", "economy"); err == nil {
		t.Fatal("booked an unknown passenger")
	}
	if _, err := airline.BookTicket("P123456", "AA999", "economy"); err == nil {
		t.Fatal("booked an unknown flight")
	}
	if _, err := airline.BookTicket("P123456", "AA100", "first"); err == nil {
		t.Fatal("booked an invalid class")
	}

	cancelled, err := airline.CancelReservation("r000001")
	if err != nil {
		t.Fatal(err)
	}
	if cancelled != economy {
		t.Fatalf("cancelled reservation = %+v, want %+v", cancelled, economy)
	}

	if _, err := airline.CancelReservation("R999999"); err == nil {
		t.Fatal("cancelled an unknown reservation")
	}

	reservations := airline.Reservations()
	if len(reservations) != 1 || reservations[0] != business {
		t.Fatalf("reservations = %+v, want only %+v", reservations, business)
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.state.Reservations) != 1 || reopened.state.Reservations[0] != business {
		t.Fatalf("reopened reservations = %+v", reopened.state.Reservations)
	}
}
