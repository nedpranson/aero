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
