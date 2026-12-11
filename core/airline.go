package core

import (
	"fmt"
	"math"
	"strings"
)

const maxSeats = 150

type Airline struct {
	path  string
	state State
}

func Open(path string) (*Airline, error) {
	state, err := loadState(path)
	if err != nil {
		return nil, err
	}
	return &Airline{path: path, state: state}, nil
}

func (a *Airline) AddAircraft(aircraft Aircraft) (Aircraft, error) {
	aircraft.ID = strings.TrimSpace(aircraft.ID)
	aircraft.Model = strings.TrimSpace(aircraft.Model)

	err := validateAircraft(aircraft)
	if err != nil {
		return Aircraft{}, err
	}

	if a.aircraftIndex(aircraft.ID) >= 0 {
		return Aircraft{}, fmt.Errorf("aircraft %s already exists", aircraft.ID)
	}

	a.state.Aircraft = append(a.state.Aircraft, aircraft)

	err = a.save()
	if err != nil {
		return Aircraft{}, err
	}

	return aircraft, nil
}

func (a *Airline) EditAircraft(aircraft Aircraft) (Aircraft, error) {
	aircraft.ID = strings.TrimSpace(aircraft.ID)
	aircraft.Model = strings.TrimSpace(aircraft.Model)

	index := a.aircraftIndex(aircraft.ID)
	if index < 0 {
		return Aircraft{}, fmt.Errorf("aircraft %s not found", aircraft.ID)
	}

	err := validateAircraft(aircraft)
	if err != nil {
		return Aircraft{}, err
	}

	a.state.Aircraft[index] = aircraft

	err = a.save()
	if err != nil {
		return Aircraft{}, err
	}

	return aircraft, nil
}

func (a *Airline) RemoveAircraft(id string) (Aircraft, error) {
	id = strings.TrimSpace(id)

	index := a.aircraftIndex(id)
	if index < 0 {
		return Aircraft{}, fmt.Errorf("aircraft %s not found", id)
	}

	aircraft := a.state.Aircraft[index]
	a.state.Aircraft = append(a.state.Aircraft[:index], a.state.Aircraft[index+1:]...)

	err := a.save()
	if err != nil {
		return Aircraft{}, err
	}

	return aircraft, nil
}

func (a *Airline) SearchAircraft(model string) []Aircraft {
	query := strings.ToLower(strings.TrimSpace(model))

	var matches []Aircraft
	for _, aircraft := range a.state.Aircraft {
		if strings.Contains(strings.ToLower(aircraft.Model), query) {
			matches = append(matches, aircraft)
		}
	}

	return matches
}

func (a *Airline) AddFlight(flight Flight) (Flight, error) {
	flight.Number = strings.TrimSpace(flight.Number)
	flight.From = strings.TrimSpace(flight.From)
	flight.To = strings.TrimSpace(flight.To)
	flight.Date = strings.TrimSpace(flight.Date)
	flight.Time = strings.TrimSpace(flight.Time)
	flight.AircraftID = strings.TrimSpace(flight.AircraftID)

	if flight.Number == "" || flight.From == "" || flight.To == "" || flight.AircraftID == "" {
		return Flight{}, fmt.Errorf("flight number, from, to and aircraft are required")
	}
	if flight.Distance <= 0 {
		return Flight{}, fmt.Errorf("distance must be greater than zero")
	}
	if a.flightIndex(flight.Number) >= 0 {
		return Flight{}, fmt.Errorf("flight %s already exists", flight.Number)
	}

	index := a.aircraftIndex(flight.AircraftID)
	if index < 0 {
		return Flight{}, fmt.Errorf("aircraft %s not found", flight.AircraftID)
	}

	aircraft := a.state.Aircraft[index]
	if flight.Distance > aircraft.MaxRange {
		return Flight{}, fmt.Errorf("distance %.0f km exceeds aircraft %s range %.0f km",
			flight.Distance, aircraft.ID, aircraft.MaxRange)
	}

	a.state.Flights = append(a.state.Flights, flight)

	err := a.save()
	if err != nil {
		return Flight{}, err
	}

	return flight, nil
}

func (a *Airline) flightIndex(number string) int {
	for i, flight := range a.state.Flights {
		if strings.EqualFold(flight.Number, strings.TrimSpace(number)) {
			return i
		}
	}
	return -1
}

func (a *Airline) AddPassenger(passenger Passenger) (Passenger, error) {
	passenger.FirstName = strings.TrimSpace(passenger.FirstName)
	passenger.LastName = strings.TrimSpace(passenger.LastName)
	passenger.DocumentNumber = strings.TrimSpace(passenger.DocumentNumber)
	passenger.BirthDate = strings.TrimSpace(passenger.BirthDate)

	if passenger.FirstName == "" || passenger.LastName == "" || passenger.DocumentNumber == "" || passenger.BirthDate == "" {
		return Passenger{}, fmt.Errorf("first name, last name, document number and birth date are required")
	}

	if a.passengerIndex(passenger.DocumentNumber) >= 0 {
		return Passenger{}, fmt.Errorf("passenger with document %s already exists", passenger.DocumentNumber)
	}

	a.state.Passengers = append(a.state.Passengers, passenger)

	err := a.save()
	if err != nil {
		return Passenger{}, err
	}

	return passenger, nil
}

func (a *Airline) passengerIndex(document string) int {
	for i, passenger := range a.state.Passengers {
		if strings.EqualFold(passenger.DocumentNumber, strings.TrimSpace(document)) {
			return i
		}
	}
	return -1
}

func (a *Airline) BookTicket(document, flightNumber, rawClass string) (Reservation, error) {
	class, err := ParseClass(rawClass)
	if err != nil {
		return Reservation{}, err
	}

	passengerIndex := a.passengerIndex(document)
	if passengerIndex < 0 {
		return Reservation{}, fmt.Errorf("passenger %s not found", strings.TrimSpace(document))
	}

	flightIndex := a.flightIndex(flightNumber)
	if flightIndex < 0 {
		return Reservation{}, fmt.Errorf("flight %s not found", strings.TrimSpace(flightNumber))
	}
	flight := a.state.Flights[flightIndex]

	aircraftIndex := a.aircraftIndex(flight.AircraftID)
	if aircraftIndex < 0 {
		return Reservation{}, fmt.Errorf("flight %s has no aircraft", flight.Number)
	}
	aircraft := a.state.Aircraft[aircraftIndex]

	used := make(map[string]bool)
	booked, classBooked := 0, 0
	for _, reservation := range a.state.Reservations {
		if !strings.EqualFold(reservation.FlightNumber, flight.Number) {
			continue
		}
		used[reservation.Seat] = true
		booked++
		if reservation.Class == class {
			classBooked++
		}
	}

	classSeats := aircraft.EconomySeats
	if class == Business {
		classSeats = aircraft.BusinessSeats
	}
	if classBooked >= classSeats {
		return Reservation{}, fmt.Errorf("no %s seats available on flight %s", class, flight.Number)
	}

	seat, err := assignSeat(aircraft, class, used)
	if err != nil {
		return Reservation{}, err
	}

	// Occupancy is measured before this ticket is added.
	occupancy := float64(booked) / float64(aircraft.TotalSeats())
	reservation := Reservation{
		Number:            a.nextReservationNumber(),
		PassengerDocument: a.state.Passengers[passengerIndex].DocumentNumber,
		FlightNumber:      flight.Number,
		Class:             class,
		Price:             calculatePrice(flight.Distance, class, occupancy),
		Seat:              seat,
	}

	a.state.Reservations = append(a.state.Reservations, reservation)

	err = a.save()
	if err != nil {
		return Reservation{}, err
	}

	return reservation, nil
}

func (a *Airline) nextReservationNumber() string {
	for n := len(a.state.Reservations) + 1; ; n++ {
		number := fmt.Sprintf("R%06d", n)
		if a.reservationIndex(number) < 0 {
			return number
		}
	}
}

func (a *Airline) CancelReservation(number string) (Reservation, error) {
	index := a.reservationIndex(number)
	if index < 0 {
		return Reservation{}, fmt.Errorf("reservation %s not found", strings.TrimSpace(number))
	}

	reservation := a.state.Reservations[index]
	a.state.Reservations = append(a.state.Reservations[:index], a.state.Reservations[index+1:]...)

	err := a.save()
	if err != nil {
		return Reservation{}, err
	}

	return reservation, nil
}

func (a *Airline) Reservations() []Reservation {
	return a.state.Reservations
}

func (a *Airline) reservationIndex(number string) int {
	for i, reservation := range a.state.Reservations {
		if strings.EqualFold(reservation.Number, strings.TrimSpace(number)) {
			return i
		}
	}
	return -1
}

func (a *Airline) save() error {
	return saveState(a.path, a.state)
}

func (a *Airline) aircraftIndex(id string) int {
	for i, aircraft := range a.state.Aircraft {
		if strings.EqualFold(aircraft.ID, strings.TrimSpace(id)) {
			return i
		}
	}
	return -1
}

func validateAircraft(aircraft Aircraft) error {
	switch {
	case aircraft.ID == "" || aircraft.Model == "":
		return fmt.Errorf("aircraft ID and model are required")
	case aircraft.EconomySeats < 0 || aircraft.BusinessSeats < 0:
		return fmt.Errorf("seat counts cannot be negative")
	case aircraft.TotalSeats() < 1 || aircraft.TotalSeats() > maxSeats:
		return fmt.Errorf("aircraft must have 1 to %d seats", maxSeats)
	case aircraft.FuelConsumption <= 0 || aircraft.MaxRange <= 0:
		return fmt.Errorf("fuel consumption and range must be greater than zero")
	}
	return nil
}

func calculatePrice(distance float64, class Class, occupancy float64) float64 {
	price := distance * 0.12
	if class == Business {
		price *= 2
	}
	if occupancy > 0.80 {
		price *= 1.25
	}
	return math.Round(price*100) / 100
}
