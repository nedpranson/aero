package core

import (
	"fmt"
	"strings"
)

type Class string

const (
	Economy  Class = "economy"
	Business Class = "business"
)

func ParseClass(raw string) (Class, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(Economy):
		return Economy, nil
	case string(Business):
		return Business, nil
	default:
		return "", fmt.Errorf("class must be economy or business")
	}
}

type Aircraft struct {
	ID              string  `json:"id"`
	Model           string  `json:"model"`
	EconomySeats    int     `json:"economySeats"`
	BusinessSeats   int     `json:"businessSeats"`
	FuelConsumption float64 `json:"fuelConsumption"`
	MaxRange        float64 `json:"maxRange"`
}

func (a Aircraft) TotalSeats() int {
	return a.EconomySeats + a.BusinessSeats
}

type Flight struct {
	Number     string  `json:"number"`
	From       string  `json:"from"`
	To         string  `json:"to"`
	Distance   float64 `json:"distance"`
	Date       string  `json:"date"`
	Time       string  `json:"time"`
	AircraftID string  `json:"aircraftID"`
}

type Passenger struct {
	FirstName      string `json:"firstName"`
	LastName       string `json:"lastName"`
	DocumentNumber string `json:"documentNumber"`
	BirthDate      string `json:"birthDate"`
}

type Reservation struct {
	Number            string  `json:"number"`
	PassengerDocument string  `json:"passengerDocument"`
	FlightNumber      string  `json:"flightNumber"`
	Class             Class   `json:"class"`
	Price             float64 `json:"price"`
	Seat              string  `json:"seat"`
}

type State struct {
	Aircraft     []Aircraft    `json:"aircraft"`
	Flights      []Flight      `json:"flights"`
	Passengers   []Passenger   `json:"passengers"`
	Reservations []Reservation `json:"reservations"`
}
