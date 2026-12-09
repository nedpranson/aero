package core

import (
	"fmt"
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

func (a *Airline) RemoveAircraft(id string) error {
	id = strings.TrimSpace(id)

	index := a.aircraftIndex(id)
	if index < 0 {
		return fmt.Errorf("aircraft %s not found", id)
	}

	a.state.Aircraft = append(a.state.Aircraft[:index], a.state.Aircraft[index+1:]...)

	return a.save()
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
